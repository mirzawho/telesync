package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/mirza/telesync/docs"
	"github.com/mirza/telesync/internal/accountauth"
	"github.com/mirza/telesync/internal/apiref"
	"github.com/mirza/telesync/internal/appconfig"
	"github.com/mirza/telesync/internal/auth"
	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/ai"
	"github.com/mirza/telesync/internal/automation/events"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/automation/queue"
	"github.com/mirza/telesync/internal/automation/recovery"
	"github.com/mirza/telesync/internal/automation/webhooks"
	"github.com/mirza/telesync/internal/automation/workflows"
	"github.com/mirza/telesync/internal/avatarcache"
	"github.com/mirza/telesync/internal/channelcopy"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/cli"
	"github.com/mirza/telesync/internal/daemonlock"
	"github.com/mirza/telesync/internal/editing"
	"github.com/mirza/telesync/internal/gateway"
	"github.com/mirza/telesync/internal/gotdclient"
	"github.com/mirza/telesync/internal/login"
	"github.com/mirza/telesync/internal/panel"
	"github.com/mirza/telesync/internal/peerstore"
	"github.com/mirza/telesync/internal/profile"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/runtime"
	"github.com/mirza/telesync/internal/secrets"
	"github.com/mirza/telesync/internal/sending"
	"github.com/mirza/telesync/internal/sessionstore"
	"github.com/mirza/telesync/internal/staging"
	"github.com/mirza/telesync/internal/supervisor"
	"github.com/mirza/telesync/internal/telemetry"
	"github.com/mirza/telesync/internal/wordpress"
	"github.com/mirza/telesync/internal/worker"
)

// runtimeDeps builds the multi-instance runtime commands.
//
// Every Telegram client in this process is either a worker (one client, one
// session) or a short-lived RPC client the gateway forwards to; the daemon
// never creates a Telegram client of its own.
func runtimeDeps(logger *log.Logger, logw io.Writer) cli.RuntimeDeps {
	return cli.RuntimeDeps{
		Daemon: func(ctx context.Context, req cli.RuntimeRequest) error {
			return runDaemon(ctx, req, logger)
		},
		Worker: func(ctx context.Context, req cli.RuntimeRequest) error {
			if req.AccountID != "" {
				return runAccountWorkerProcess(ctx, req.AccountID, req.Config, logger, logw)
			}
			return runWorkerProcess(ctx, req.Client, req.Config, logger, logw)
		},
		Login: func(ctx context.Context, req cli.RuntimeRequest) (login.Result, error) {
			return runAuth(ctx, req.Client, logw)
		},
		Admin: &cli.AdminDeps{CreateOrPromote: createAdministrator},
	}
}

// panelBasePath is where the admin web application and its assets live. The
// API remains mounted independently at the origin root.
const panelBasePath = "/admin"

// panelHandler serves the panel embedded at build time. A binary built around
// only the API carries no panel, and its answers say how to add it.
func panelHandler() http.Handler {
	files := http.FileServerFS(panel.Files())
	if !panelBuilt() {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintln(w, "This binary was built without the admin panel. "+
				"Run `make build` (it builds the panel and folds it in), then restart.")
		})
	}
	return http.StripPrefix(panelBasePath, files)
}

// panelBuilt reports whether the embedded tree holds the panel's page.
func panelBuilt() bool {
	_, err := fs.Stat(panel.Files(), "index.html")
	return err == nil
}

// newSendService builds the direct-sending pipeline.
//
// Like newBackgroundPublisher it is a function of its own so that a field here
// is written once and can be pinned by a test. Each one is load-bearing: an
// operation that cannot resolve its account, read its staged attachment or
// reach the queue is a message that was promised and will never be sent.
func newSendService(
	cfg appconfig.SendConfig,
	sender *publishing.Service,
	store *channelstore.Store,
	area *staging.Staging,
	jobs *queue.Enqueuer,
	logf func(string, ...any),
) *sending.Service {
	return &sending.Service{
		Sender:           sender,
		Operations:       store,
		Staging:          area,
		Jobs:             jobs,
		HistoryRetention: time.Duration(cfg.HistoryRetentionDays) * 24 * time.Hour,
		Logf:             logf,
	}
}

// editWorkers resolves each background edit to the worker belonging to its
// client key. It never substitutes another connection when one is unavailable.
type editWorkers struct {
	workers gateway.Registry
}

func (r editWorkers) EditMessage(ctx context.Context, clientKey string, req rpc.EditRequest) (rpc.EditResult, error) {
	w, ok := r.workers.Worker(clientKey)
	if !ok || w == nil {
		return rpc.EditResult{}, rpc.ErrUnavailable
	}
	return w.EditMessage(ctx, req)
}

func (r editWorkers) Message(ctx context.Context, clientKey string, channelID int64, messageID int) (rpc.MessagePage, error) {
	w, ok := r.workers.Worker(clientKey)
	if !ok || w == nil {
		return rpc.MessagePage{}, rpc.ErrUnavailable
	}
	return w.Message(ctx, channelID, messageID)
}

// accountWorkerRegistry is the daemon's live account_id -> worker map. Login
// completion adds to it only after persistence has confirmed authorization;
// account removal drops the worker only after its Runner has stopped.
type accountWorkerRegistry struct {
	mu      sync.RWMutex
	workers map[string]gateway.Worker
}

func newAccountWorkerRegistry() *accountWorkerRegistry {
	return &accountWorkerRegistry{workers: make(map[string]gateway.Worker)}
}

func (r *accountWorkerRegistry) Worker(accountID string) (gateway.Worker, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	w, ok := r.workers[accountID]
	return w, ok
}

func (r *accountWorkerRegistry) register(accountID string, w gateway.Worker) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.workers[accountID] = w
}

func (r *accountWorkerRegistry) remove(accountID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.workers, accountID)
}

type accountProfileSyncRunner struct {
	store    *channelstore.Store
	workers  *accountWorkerRegistry
	interval time.Duration
	logf     func(string, ...any)
}

func (r accountProfileSyncRunner) Run(ctx context.Context) error {
	interval := r.interval
	if interval <= 0 {
		interval = time.Minute
	}
	syncProfiles := func() {
		accounts, err := r.store.ListRunnerAccounts(ctx)
		if err != nil {
			r.logf("daemon: Telegram profile inventory refresh failed: %v", err)
			return
		}
		for _, account := range accounts {
			if ctx.Err() != nil {
				return
			}
			worker, ok := r.workers.Worker(account.ID)
			if !ok {
				continue
			}
			callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			profile, err := worker.Profile(callCtx)
			cancel()
			if err != nil || !profile.Authorized || profile.User == nil {
				continue
			}
			err = r.store.UpdateProfile(ctx, account.ID, channelstore.AccountProfile{
				RemoteUserID: profile.User.ID,
				FirstName:    profile.User.FirstName,
				LastName:     profile.User.LastName,
				Username:     profile.User.Username,
			})
			if err != nil && !errors.Is(err, channelstore.ErrAccountNotFound) {
				r.logf("daemon: account=%s Telegram profile refresh failed: %v", account.ID, err)
			}
		}
	}
	syncProfiles()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			syncProfiles()
		}
	}
}

const accountSessionKeyVersion = 1

func accountLoginService(
	cfg appconfig.Config,
	store *channelstore.Store,
	encrypter *secrets.Encrypter,
) (*accountauth.Service, error) {
	factory, err := gotdclient.NewAccountAuthFactory(gotdclient.AccountAuthFactoryConfig{
		ResolveSpec: func(attempt accountauth.LoginAttempt) (*profile.Spec, error) {
			cl, ok := cfg.Find(attempt.ServerKey)
			if !ok || !cl.Enabled {
				return nil, errors.New("the selected server definition is unavailable")
			}
			switch attempt.NetworkType {
			case channelstore.NetworkTelegram:
				if cl.Type != appconfig.Official || cl.Server != nil {
					return nil, errors.New("the selected server definition does not match the network")
				}
			case channelstore.NetworkCustom:
				if cl.Type != appconfig.Custom || cl.Server == nil {
					return nil, errors.New("the selected server definition does not match the network")
				}
			default:
				return nil, errors.New("the login attempt has an unknown network")
			}
			return profile.FromClient(cl)
		},
		SessionDir: cfg.Runtime.SessionDir,
		Encrypter:  encrypter,
		KeyVersion: accountSessionKeyVersion,
	})
	if err != nil {
		return nil, fmt.Errorf("configure the account MTProto login adapter: %w", err)
	}
	service, err := accountauth.New(accountauth.Config{
		Attempts: loginAttemptStoreAdapter{store: store.LoginAttempts()},
		MTProto:  factory,
		Accounts: newAccountSessionHandoff(
			store, cfg.Runtime.SessionDir, encrypter, accountSessionKeyVersion,
		),
		// The gateway has no QR display/confirm routes, so advertising QR would
		// strand a login after the token was created.
		QRSupported: false,
	})
	if err != nil {
		return nil, fmt.Errorf("configure account login service: %w", err)
	}
	return service, nil
}

func accountRunnerRef(cfg appconfig.Config, account channelstore.Account) (supervisor.AccountRef, error) {
	if account.OwnerUserID <= 0 || account.RemoteUserID <= 0 {
		return supervisor.AccountRef{}, errors.New("account has no verified owner or remote identity")
	}
	cl, ok := cfg.Find(account.ServerKey)
	if !ok || !cl.Enabled {
		return supervisor.AccountRef{}, errors.New("account server definition is unavailable")
	}
	ref := supervisor.AccountRef{
		ID: account.ID, OwnerUserID: account.OwnerUserID, ServerKey: account.ServerKey,
		NetworkType: account.NetworkType, AppID: cl.AppID, APIHash: cl.APIHash,
	}
	switch account.NetworkType {
	case channelstore.NetworkTelegram:
		if cl.Type != appconfig.Official || cl.Server != nil {
			return supervisor.AccountRef{}, errors.New("account does not match its official server definition")
		}
	case channelstore.NetworkCustom:
		if cl.Type != appconfig.Custom || cl.Server == nil {
			return supervisor.AccountRef{}, errors.New("account does not match its custom server definition")
		}
		ref.Server = &supervisor.Server{
			Host: cl.Server.Host, Port: cl.Server.Port, DCID: cl.Server.DCID,
			RSAPublicKeyPath: cl.Server.RSAPublicKeyPath,
			Transport:        cl.Server.Transport, Routing: cl.Server.Routing,
			Obfuscated: cl.Server.Obfuscated,
		}
	default:
		return supervisor.AccountRef{}, errors.New("account has an unknown network type")
	}
	if err := ref.Valid(); err != nil {
		return supervisor.AccountRef{}, err
	}
	return ref, nil
}

func accountWorkerSocket(cfg appconfig.Config, accountID string) (string, error) {
	paths, err := supervisor.AccountPaths(
		cfg.Runtime.RunDir, cfg.Runtime.SessionDir, cfg.Runtime.PeerDir, accountID,
	)
	if err != nil {
		return "", err
	}
	return paths.SocketPath, nil
}

func (r *accountWorkerRegistry) addRunner(
	cfg appconfig.Config,
	sup *supervisor.Supervisor,
	account channelstore.Account,
	requestTimeout time.Duration,
) error {
	ref, err := accountRunnerRef(cfg, account)
	if err != nil {
		return err
	}
	socket, err := accountWorkerSocket(cfg, account.ID)
	if err != nil {
		return err
	}
	r.register(account.ID, rpc.NewClient(socket, requestTimeout))
	if err := sup.Add(ref); err != nil && !errors.Is(err, supervisor.ErrWorkerBudgetExhausted) {
		r.remove(account.ID)
		return err
	}
	return nil
}

func accountRunnerStatus(
	ctx context.Context,
	account channelstore.Account,
	sup *supervisor.Supervisor,
	workers gateway.Registry,
) string {
	state, exists := sup.AccountState(account.ID)
	if !exists {
		switch account.Status {
		case channelstore.AccountStatusConnecting,
			channelstore.AccountStatusAuthenticationRequired,
			channelstore.AccountStatusDisabled,
			channelstore.AccountStatusRemoved:
			return account.Status
		default:
			return channelstore.AccountStatusDisconnected
		}
	}
	switch state.Phase {
	case supervisor.PhaseStarting, supervisor.PhaseDeferred:
		return channelstore.AccountStatusConnecting
	case supervisor.PhaseBackoff:
		return channelstore.AccountStatusReconnecting
	case supervisor.PhaseFailed:
		return channelstore.AccountStatusError
	case supervisor.PhaseStopped:
		return channelstore.AccountStatusDisconnected
	case supervisor.PhaseRunning:
		worker, ok := workers.Worker(account.ID)
		if !ok {
			return channelstore.AccountStatusError
		}
		health, err := worker.Health(ctx)
		if err != nil {
			return channelstore.AccountStatusReconnecting
		}
		wantType := ""
		switch account.NetworkType {
		case channelstore.NetworkTelegram:
			wantType = string(appconfig.Official)
		case channelstore.NetworkCustom:
			wantType = string(appconfig.Custom)
		}
		if health.AccountID != account.ID || health.OwnerUserID != account.OwnerUserID ||
			health.Key != account.ServerKey || health.Type != wantType {
			return channelstore.AccountStatusError
		}
		if health.Authorized && health.State == rpc.StateConnected {
			return channelstore.AccountStatusConnected
		}
		switch health.State {
		case rpc.StateNeedsAuth:
			return channelstore.AccountStatusAuthenticationRequired
		case rpc.StateStarting:
			return channelstore.AccountStatusConnecting
		case rpc.StateError:
			return channelstore.AccountStatusError
		default:
			return channelstore.AccountStatusReconnecting
		}
	default:
		return channelstore.AccountStatusError
	}
}

// runDaemon supervises worker processes and serves the public API.
// newBackgroundPublisher builds the pipeline the background jobs publish
// through. It is a function of its own because one field here is load-bearing
// and easy to drop: a publication is recorded against the account it runs
// under, so the service has to be able to resolve that account again at
// execution time. Without a resolver every background publish is refused with
// "this deployment cannot resolve the account a background publication runs
// under" — the interactive route passes its own actor and would not notice.
func newBackgroundPublisher(
	registry publishing.Registry,
	store *channelstore.Store,
	secrets publishing.SecretBox,
	logf func(string, ...any),
) *publishing.Service {
	return &publishing.Service{
		Workers:    registry,
		Channels:   store,
		Publishes:  store,
		Sites:      store,
		SiteClient: wordpress.NewClient(),
		Secrets:    secrets,
		Actors:     store,
		Logf:       logf,
	}
}

// accountSessionStore is the persistence the login service needs, with the two
// additional methods required to turn its on-disk AccountBox into the durable
// session fields used by startup Runner discovery.
type accountSessionStore interface {
	accountauth.AccountStore
	ByID(ctx context.Context, ownerUserID int64, id string) (channelstore.Account, error)
	UpdateSession(ctx context.Context, ownerUserID int64, id string, box secrets.Box, keyVersion int) error
}

// accountSessionHandoff copies the completed login's sealed AccountBox into the
// account row before marking that account connected. AccountBox remains the
// gotd session.Storage; SQLite's sealed copy is what lets startup select only
// accounts that have durable, account-bound session state.
type accountSessionHandoff struct {
	store      accountSessionStore
	sessionDir string
	encrypter  *secrets.Encrypter
	keyVersion int
}

func newAccountSessionHandoff(
	store accountSessionStore,
	sessionDir string,
	encrypter *secrets.Encrypter,
	keyVersion int,
) *accountSessionHandoff {
	return &accountSessionHandoff{
		store:      store,
		sessionDir: sessionDir,
		encrypter:  encrypter,
		keyVersion: keyVersion,
	}
}

func (h *accountSessionHandoff) CreatePending(
	ctx context.Context,
	ownerUserID int64,
	accountID, serverKey, networkType string,
) error {
	return h.store.CreatePending(ctx, ownerUserID, accountID, serverKey, networkType)
}

func (h *accountSessionHandoff) CompletePending(
	ctx context.Context,
	ownerUserID int64,
	accountID string,
	user accountauth.AuthorizedUser,
) error {
	if h == nil || h.store == nil || h.encrypter == nil || h.keyVersion < 1 {
		return errors.New("account session handoff is not configured")
	}
	account, err := h.store.ByID(ctx, ownerUserID, accountID)
	if err != nil {
		return fmt.Errorf("read the pending account identity: %w", err)
	}
	box, err := sessionstore.NewAccountBox(sessionstore.AccountBoxConfig{
		Dir:         h.sessionDir,
		AccountID:   accountID,
		Encrypter:   h.encrypter,
		KeyVersion:  h.keyVersion,
		NetworkKey:  account.ServerKey,
		NetworkType: account.NetworkType,
	})
	if err != nil {
		return fmt.Errorf("open the account-bound session store: %w", err)
	}
	plaintext, err := box.OpenFile(box.Path())
	if err != nil {
		return fmt.Errorf("read the completed account session: %w", err)
	}
	sealed, err := h.encrypter.SealWithAAD(plaintext, sessionstore.AccountAAD(accountID, h.keyVersion))
	if err != nil {
		return fmt.Errorf("seal the completed account session for persistence: %w", err)
	}
	if err := h.store.UpdateSession(ctx, ownerUserID, accountID, sealed, h.keyVersion); err != nil {
		return fmt.Errorf("persist the completed account session: %w", err)
	}
	if err := h.store.CompletePending(ctx, ownerUserID, accountID, user); err != nil {
		return fmt.Errorf("complete the pending account: %w", err)
	}
	return nil
}

func (h *accountSessionHandoff) ReleasePending(ctx context.Context, ownerUserID int64, accountID string) error {
	return h.store.ReleasePending(ctx, ownerUserID, accountID)
}

func runDaemon(ctx context.Context, req cli.RuntimeRequest, logger *log.Logger) error {
	cfg := req.Config
	// A persistence directory belongs to one daemon. Without this process lock,
	// two daemons could race account restoration, queue leases and SQLite writes
	// even if they listen on different API addresses or use different socket
	// directories.
	persistenceLock, err := daemonlock.Acquire(filepath.Join(cfg.Runtime.DataDir, "daemon.lock"))
	if err != nil {
		return fmt.Errorf("lock the persistence directory: %w", err)
	}
	defer persistenceLock.Close()

	accountEncrypter, err := cfg.Accounts.Encrypter()
	accountSessionsEnabled := err == nil
	if err != nil {
		if len(cfg.Clients) != 0 || !errors.Is(err, secrets.ErrKeyNotSet) {
			return fmt.Errorf("configure account session encryption: %w", err)
		}
		logger.Printf("daemon: Telegram account login and session features are disabled: " +
			"account session encryption key is not configured")
	}

	accountWorkers := newAccountWorkerRegistry()

	// The database and the avatar cache belong to the daemon, not to a worker:
	// one process owns them, so the selection and the cache cannot diverge
	// between client processes.
	store, err := channelstore.Open(filepath.Join(cfg.Runtime.DataDir, "channels.db"),
		channelstore.Options{})
	if err != nil {
		return fmt.Errorf("open the channel database: %w", err)
	}
	defer store.Close()

	var loginService *accountauth.Service
	if accountSessionsEnabled {
		loginService, err = accountLoginService(cfg, store, accountEncrypter)
		if err != nil {
			return err
		}
		loginRecovery, recoverErr := loginService.Recover(ctx)
		if recoverErr != nil {
			return fmt.Errorf("recover interrupted account logins: %w", recoverErr)
		}
		if loginRecovery.Incomplete+loginRecovery.Purged > 0 {
			logger.Printf("daemon: account login recovery settled %d incomplete attempt(s), released %d pending account(s), purged %d old attempt(s)",
				loginRecovery.Incomplete, loginRecovery.AccountsReleased, loginRecovery.Purged)
		}
	}

	cache, err := avatarcache.Open(cfg.Runtime.CacheDir, avatarcache.Options{
		TTL:  cfg.Runtime.AvatarTTL,
		Logf: logger.Printf,
	})
	if err != nil {
		return fmt.Errorf("open the avatar cache: %w", err)
	}
	if removed, cleanupErr := cache.Cleanup(ctx); cleanupErr != nil {
		logger.Printf("daemon: avatar cache cleanup: %v", cleanupErr)
	} else if removed > 0 {
		logger.Printf("daemon: avatar cache cleanup removed %d expired entries", removed)
	}

	opts := supervisor.Options{
		ConfigPath:          req.ConfigPath,
		RunDir:              cfg.Runtime.RunDir,
		SessionDir:          cfg.Runtime.SessionDir,
		PeerDir:             cfg.Runtime.PeerDir,
		RestartInitialDelay: cfg.Runtime.RestartInitialDelay,
		RestartMaxDelay:     cfg.Runtime.RestartMaxDelay,
		MaxRestartAttempts:  cfg.Runtime.MaxRestartAttempts,
		StartupTimeout:      cfg.Runtime.StartupTimeout,
		ShutdownTimeout:     cfg.Runtime.ShutdownTimeout,
		ProbeInterval:       250 * time.Millisecond,
		LivenessInterval:    30 * time.Second,
		LivenessFailures:    3,
		Logf:                logger.Printf,
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve the running binary: %w", err)
	}
	opts.BinaryPath = self

	sup := supervisor.New(opts, execLauncher{}, accountSocketProber{timeout: 2 * time.Second})

	var runnerRecords []channelstore.Account
	if accountSessionsEnabled {
		runnerRecords, err = store.ListRunnerAccounts(ctx)
		if err != nil {
			return fmt.Errorf("discover persisted account Runners: %w", err)
		}
	}
	runnerRefs := make([]supervisor.AccountRef, 0, len(runnerRecords))
	for _, account := range runnerRecords {
		ref, err := accountRunnerRef(cfg, account)
		if err != nil {
			logger.Printf("daemon: account=%s is not restorable with the configured server definition: %v",
				account.ID, err)
			continue
		}
		socket, err := accountWorkerSocket(cfg, account.ID)
		if err != nil {
			logger.Printf("daemon: account=%s has invalid private worker paths: %v", account.ID, err)
			continue
		}
		accountWorkers.register(account.ID, rpc.NewClient(socket, cfg.API.RequestTimeout))
		runnerRefs = append(runnerRefs, ref)
	}

	accountAuthorized := func(ctx context.Context, owner int64, attempt accountauth.LoginAttempt) {
		if attempt.OwnerUserID != owner || attempt.AccountID == "" {
			logger.Printf("daemon: authorized login has no matching owner/account identity")
			return
		}
		account, err := store.ByID(ctx, owner, attempt.AccountID)
		if err != nil {
			logger.Printf("daemon: account=%s authorized login could not be loaded: %v", attempt.AccountID, err)
			return
		}
		if account.Status != channelstore.AccountStatusConnected ||
			account.ServerKey != attempt.ServerKey || account.RemoteUserID <= 0 {
			logger.Printf("daemon: account=%s authorized login is not eligible for Runner startup", account.ID)
			return
		}
		if err := accountWorkers.addRunner(cfg, sup, account, cfg.API.RequestTimeout); err != nil {
			logger.Printf("daemon: account=%s Runner startup could not be registered: %v", account.ID, err)
			return
		}
		if worker, ok := accountWorkers.Worker(account.ID); ok {
			profileCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			profile, profileErr := worker.Profile(profileCtx)
			cancel()
			if profileErr == nil && profile.Authorized && profile.User != nil {
				profileErr = store.UpdateProfile(ctx, account.ID, channelstore.AccountProfile{
					RemoteUserID: profile.User.ID,
					FirstName:    profile.User.FirstName,
					LastName:     profile.User.LastName,
					Username:     profile.User.Username,
				})
			}
			if profileErr != nil {
				logger.Printf("daemon: account=%s initial Telegram profile sync failed; retaining saved identity: %v",
					account.ID, profileErr)
			}
		}
		logger.Printf("daemon: account=%s Runner registered after authorization", account.ID)
	}
	stopAccount := func(ctx context.Context, owner int64, accountID string) error {
		if _, err := store.ByID(ctx, owner, accountID); err != nil {
			return err
		}
		err := sup.Remove(accountID)
		if err != nil && !errors.Is(err, supervisor.ErrAccountNotSupervised) {
			return err
		}
		accountWorkers.remove(accountID)
		return nil
	}
	clearAccountSession := func(ctx context.Context, owner int64, account channelstore.Account) error {
		if err := store.ClearSession(ctx, owner, account.ID); err != nil {
			return err
		}
		keyVersion := account.SessionEncKeyVersion
		if keyVersion < 1 {
			keyVersion = accountSessionKeyVersion
		}
		box, err := sessionstore.NewAccountBox(sessionstore.AccountBoxConfig{
			Dir: cfg.Runtime.SessionDir, AccountID: account.ID,
			Encrypter: accountEncrypter, KeyVersion: keyVersion,
			NetworkKey: account.ServerKey, NetworkType: account.NetworkType,
		})
		if err != nil {
			return err
		}
		return box.Discard()
	}
	if !accountSessionsEnabled {
		// Keep account removal fail-closed: clearing a session with no key cannot
		// be claimed to have removed its local session material safely.
		clearAccountSession = func(context.Context, int64, channelstore.Account) error {
			return secrets.ErrKeyNotSet
		}
	}
	accountStatus := func(ctx context.Context, account channelstore.Account) string {
		return accountRunnerStatus(ctx, account, sup, accountWorkers)
	}

	// Access tokens are issued by the daemon; a missing key is a startup error
	// rather than a silent fallback to "login does not work".
	var tokens *auth.Tokens
	if cfg.API.JWT.Secret != "" {
		tokens, err = auth.NewTokens(auth.TokenOptions{Secret: []byte(cfg.API.JWT.Secret), TTL: cfg.API.JWT.TTL})
		if err != nil {
			return fmt.Errorf("configure access tokens: %w", err)
		}
	}

	// WordPress site credentials are sealed with a key from the operator's
	// environment. Without one the WordPress routes answer 503: a credential
	// is never stored unsealed.
	var seal gateway.SecretBox
	if enc, err := cfg.API.WordPress.Encrypter(); err != nil {
		logger.Printf("daemon: wordpress sites disabled: %v", err)
	} else {
		seal = enc
	}

	// The OpenAPI source and Scalar UI are served by the same Go process. The
	// gateway owns the /admin mount, so the reference handler uses that prefix
	// only to form its spec URL.
	docsHandler := apiref.NewHandler(docs.OpenAPISpec())

	// Background automation. The services are built here because they need the
	// database and the secret box, and both belong to the daemon. With the
	// subsystem switched off nothing is built and the automation routes answer
	// 503 rather than appearing to work.
	// The durable queue is shared by everything that runs in the background:
	// webhook deliveries, workflow runs and direct sends. One queue, one pool of
	// workers and one retry policy, because a deployment should not have to
	// decide twice how much background work may run at once.
	jobHandlers := automation.JobHandlers{}
	enqueuer := queue.NewEnqueuer(store, cfg.Automation.MaxAttempts)

	// The publisher is the v0.0.2 one, called from the background as well as
	// from the route, so the two cannot drift apart. It is what a direct send
	// goes out through too: the destination, its permissions, how a message is
	// built and what a failure means are shared with a publish, and only where
	// the content came from differs.
	publishingRegistry := publishing.RegistryFunc(func(accountID string) (publishing.Worker, bool) {
		w, ok := accountWorkers.Worker(accountID)
		return w, ok
	})
	publisher := newBackgroundPublisher(publishingRegistry, store, seal, logger.Printf)
	var copyService *channelcopy.Service
	// Channel copies use the same durable background queue as automation and
	// direct sends. Do not expose an accepting API when neither subsystem will
	// start a queue runner.
	if cfg.Automation.Enabled || cfg.Send.Enabled {
		copyWorkers := channelcopy.WorkerRegistryFunc(func(accountID string) (channelcopy.Worker, bool) {
			worker, ok := accountWorkers.Worker(accountID)
			if !ok {
				return nil, false
			}
			copyWorker, ok := worker.(channelcopy.Worker)
			return copyWorker, ok
		})
		copyService = channelcopy.New(channelcopy.Config{
			Store: store, Workers: copyWorkers, Publisher: publisher,
			Authorizers: store, Enqueuer: enqueuer,
			RetryDelay: cfg.Automation.RetryDelay,
		})
		jobHandlers[automation.JobTelegramChannelCopy] = copyService.Execute
	}

	var (
		autoWebhooks  automation.WebhookService
		autoWorkflows automation.WorkflowService
		autoStatus    automation.AutomationStatusSource
	)
	if cfg.Automation.Enabled {
		if seal == nil {
			return fmt.Errorf("automation is enabled but no encryption key is configured; " +
				"webhook secrets cannot be stored unsealed (api.wordpress.encryption_key_env, " +
				"encryption_key_path or encryption_key)")
		}

		// The ingest socket is how a worker's update stream reaches the
		// database this process owns. It is one socket for the deployment — not
		// one per client — and it is private and local: a worker sends
		// observations and update-state writes over it, and nothing else can
		// reach it. The handler persists and fans out; it never blocks a worker
		// on a delivery or an AI call.
		autoSocket := automationSocketPath(cfg)
		if err := supervisor.RemoveStaleSocket(autoSocket); err != nil {
			return fmt.Errorf("clear the automation socket: %w", err)
		}
		ingestLn, err := worker.Listen(autoSocket)
		if err != nil {
			return fmt.Errorf("listen on the automation socket %s: %w", autoSocket, err)
		}
		ingestHandler := rpc.NewAutomationHandler(
			events.NewRPCIngestBackend(
				events.NewIngestor(store, enqueuer, store, store, store).
					WithSourceEditPropagator(copyService).
					WithLogf(logger.Printf),
				// The lookup is account-scoped on purpose: two users watching the
				// same remote channel hold two registrations, and an observation
				// must resolve to the row belonging to the account that saw it.
				// Resolving by remote channel id alone would hand one user's
				// messages to the other's automation.
				events.ChannelLookupFunc(func(ctx context.Context, accountID, clientKey string, channelID int64) (events.ChannelRegistration, bool, error) {
					id, ownerUserID, ok, err := store.ManagedChannelForAccount(ctx, accountID, clientKey, channelID)
					if err != nil || !ok {
						return events.ChannelRegistration{}, ok, err
					}
					return events.ChannelRegistration{
						ManagedChannelID: id,
						AccountID:        accountID,
						OwnerUserID:      ownerUserID,
					}, true, nil
				}),
			),
			recovery.NewStateBackend(store),
		)
		go func() {
			if serveErr := worker.Serve(ctx, ingestLn, ingestHandler); serveErr != nil {
				logger.Printf("daemon: automation ingest socket stopped: %v", serveErr)
			}
		}()
		logger.Printf("daemon: automation ingest listening on %s", autoSocket)

		hooks, err := webhooks.New(webhooks.Config{
			PublicBaseURL: cfg.API.PublicBaseURL,
			Webhooks:      cfg.Automation.Webhooks,
			Store:         store,
			Secrets:       seal,
			Events:        store.AutomationEvent,
			// The payload names the channel it came from, so a receiver can tell
			// which channel a message belongs to without calling back into this
			// installation. The labels come from the managed row; the
			// identifiers stay on the event.
			Channels: func(ctx context.Context, managedChannelID int64) (webhooks.Channel, bool, error) {
				ch, found, err := store.GetByID(ctx, managedChannelID)
				if err != nil || !found {
					return webhooks.Channel{}, found, err
				}
				return webhooks.Channel{Type: ch.PeerType, Title: ch.Title, Username: ch.Username}, true, nil
			},
			Jobs:   enqueuer,
			Reopen: enqueuer.Reopen,
			Logf:   logger.Printf,
		})
		if err != nil {
			return fmt.Errorf("configure webhooks: %w", err)
		}
		autoWebhooks = hooks

		var processor automation.AIProcessor
		if cfg.Automation.AI.Enabled {
			processor, err = ai.New(cfg.Automation.AI)
			if err != nil {
				return fmt.Errorf("configure AI polishing: %w", err)
			}
		}

		engine := &workflows.Handler{
			Workflows: store,
			Runs:      store,
			Events:    store,
			Publisher: publisher,
			AI:        processor,
			Outbound:  store,
			Networks:  networkKeys{config: cfg},
			Workers:   publishingRegistry,
			Logf:      logger.Printf,
		}
		autoWorkflows = &workflows.Service{Store: store, Terms: publisher, Logf: logger.Printf}
		autoStatus = &workflows.Status{
			Store:   store,
			Enabled: cfg.Automation.Enabled,
			Workers: cfg.Automation.Workers,
		}

		jobHandlers[automation.JobWebhookDelivery] = hooks.Handler()
		jobHandlers[automation.JobWorkflowRun] = engine.HandleJob
		logger.Printf("daemon: automation enabled (%d workers)", cfg.Automation.Workers)
	} else {
		logger.Printf("daemon: automation disabled")
	}

	// Direct sending: a message a caller composed and a file they uploaded,
	// accepted over HTTP and delivered here, long after the request that asked
	// for it has been answered.
	var (
		sendService *sending.Service
		editService *editing.Service
	)
	if cfg.Send.Enabled {
		area, err := staging.Open(cfg.Send.StagingDir, cfg.Send.MaxFileBytes)
		if err != nil {
			return fmt.Errorf("open the send staging directory %s: %w", cfg.Send.StagingDir, err)
		}
		sendService = newSendService(cfg.Send, publisher, store, area, enqueuer, logger.Printf)
		jobHandlers[automation.JobTelegramMessageSend] = sendService.Execute
		editService = &editing.Service{
			Sender:           publisher,
			Editor:           editWorkers{workers: accountWorkers},
			Channels:         store,
			Operations:       store,
			Staging:          area,
			Jobs:             enqueuer,
			HistoryRetention: time.Duration(cfg.Send.HistoryRetentionDays) * 24 * time.Hour,
			Logf:             logger.Printf,
		}
		jobHandlers[automation.JobTelegramMessageEdit] = editService.Execute
		if copyService != nil {
			copyService.SetEditAcceptor(editService)
		}

		// A crash can leave an attachment nobody recorded or an operation whose
		// attachment is gone. Both are settled here, at start-up, before any send
		// is accepted — so a caller is never told their message is queued when
		// the bytes it needs are not there.
		var editHeldMedia []string
		if editService != nil {
			if err := editService.Cleanup(ctx); err != nil {
				return fmt.Errorf("reconcile message edit history: %w", err)
			}
			editHeldMedia, err = editService.HeldMediaNames(ctx)
			if err != nil {
				return fmt.Errorf("list message edit attachments: %w", err)
			}
		}
		report, err := sendService.CleanupKeeping(ctx, editHeldMedia)
		if err != nil {
			return fmt.Errorf("reconcile the send staging area: %w", err)
		}
		logger.Printf("daemon: direct sending enabled (staging %s, limit %d bytes, "+
			"%d expired operation(s), %d orphaned attachment(s), %d incomplete operation(s), %d partial upload(s))",
			cfg.Send.StagingDir, cfg.Send.MaxFileBytes,
			report.ExpiredOperations, report.AbandonedAttachments,
			report.IncompleteOperations, report.PartialUploads)
	} else {
		logger.Printf("daemon: direct sending disabled")
	}

	var autoRunner runtime.BackgroundRunner
	if len(jobHandlers) > 0 {
		autoRunner = queue.New(store, jobHandlers, queue.Config{
			Workers:         cfg.Automation.Workers,
			PollInterval:    cfg.Automation.PollInterval,
			RetryDelay:      cfg.Automation.RetryDelay,
			Lease:           cfg.Automation.JobLease,
			MaxAttempts:     cfg.Automation.MaxAttempts,
			PublishInterval: cfg.Automation.PublishInterval,
		}, queue.WithLogf(logger.Printf))
	}

	telemetryRunner, err := telemetry.New(telemetry.Config{
		Accounts: store,
		Worker: func(accountID string) (telemetry.HealthWorker, bool) {
			worker, ok := accountWorkers.Worker(accountID)
			return worker, ok
		},
		Samples: store,
		Logf:    logger.Printf,
	})
	if err != nil {
		return fmt.Errorf("configure connection telemetry: %w", err)
	}
	var wordpressRunner runtime.BackgroundRunner
	if seal != nil {
		wordpressRunner, err = telemetry.NewWordPressCollector(telemetry.WordPressCollectorConfig{
			Sites: store,
			Credential: func(ctx context.Context, id int64) (channelstore.WordPressSite, string, error) {
				site, found, err := store.GetWordPressSite(ctx, id)
				if err != nil {
					return channelstore.WordPressSite{}, "", err
				}
				if !found {
					return channelstore.WordPressSite{}, "", channelstore.ErrSiteNotFound
				}
				password, err := seal.Open(site.Credential)
				if err != nil {
					return channelstore.WordPressSite{}, "", err
				}
				return site, password, nil
			},
			Client: wordpress.NewClient(), Samples: store,
			Interval:    cfg.Runtime.WordPressSampleInterval,
			AuthEvery:   cfg.Runtime.WordPressAuthInterval,
			Retention:   cfg.Runtime.WordPressRetention,
			Concurrency: cfg.Runtime.WordPressConcurrency,
			Logf:        logger.Printf,
		})
		if err != nil {
			return fmt.Errorf("configure WordPress monitoring: %w", err)
		}
	}
	// Keep the rate baselines independent: five-second live HTTP reads must not
	// reset the background collector's network-counter sampling interval.
	hardwareSource := telemetry.NewSystemHardwareSource(cfg.Runtime.DataDir)
	hardwareCollectorSource := telemetry.NewSystemHardwareSource(cfg.Runtime.DataDir)
	hardwareRunner, err := telemetry.NewHardwareCollector(telemetry.HardwareCollectorConfig{
		Source: hardwareCollectorSource, Samples: store,
		Interval:  cfg.Runtime.HardwareSampleInterval,
		Retention: cfg.Runtime.HardwareRetention,
		Logf:      logger.Printf,
	})
	if err != nil {
		return fmt.Errorf("configure hardware telemetry: %w", err)
	}
	backgroundTelemetry := telemetry.RunnerGroup{telemetryRunner, hardwareRunner}
	if accountSessionsEnabled {
		backgroundTelemetry = append(backgroundTelemetry, accountProfileSyncRunner{
			store: store, workers: accountWorkers, interval: time.Minute, logf: logger.Printf,
		})
	}
	if wordpressRunner != nil {
		backgroundTelemetry = append(backgroundTelemetry, wordpressRunner)
	}

	var accountSupervisor runtime.AccountSupervisor
	var accountAuthorizedCallback func(context.Context, int64, accountauth.LoginAttempt)
	if accountSessionsEnabled {
		accountSupervisor = sup
		accountAuthorizedCallback = accountAuthorized
	}
	return runtime.RunDaemon(ctx, runtime.DaemonOptions{
		Config:              cfg,
		AccountSupervisor:   accountSupervisor,
		AccountRunners:      runnerRefs,
		WorkerRegistry:      accountWorkers,
		AccountLogins:       loginService,
		AccountAuthorized:   accountAuthorizedCallback,
		AccountStatus:       accountStatus,
		StopAccount:         stopAccount,
		ClearAccountSession: clearAccountSession,
		Channels:            store,
		Categories:          store,
		Publishes:           store,
		Send:                sendService,
		Edit:                editService,
		ChannelCopies:       copyService,
		Users:               store,
		WordPress:           store,
		// The daemon's own client: public https hosts only, every connection
		// checked at dial time, no redirects, bounded time and body.
		WordPressClient:         wordpress.NewClient(),
		WordPressSampleInterval: cfg.Runtime.WordPressSampleInterval,
		Secrets:                 seal,
		Tokens:                  tokens,
		Avatars:                 cache,
		Docs:                    docsHandler,
		Panel:                   panelHandler(),
		AdminBasePath:           panelBasePath,
		AutomationWebhooks:      autoWebhooks,
		AutomationWorkflows:     autoWorkflows,
		AutomationStatus:        autoStatus,
		AutomationRunner:        autoRunner,
		TelemetryRunner:         backgroundTelemetry,
		HardwareSource:          hardwareSource,
		Listen:                  func(addr string) (net.Listener, error) { return net.Listen("tcp", addr) },
		Logf:                    logger.Printf,
	})
}

// networkKeys resolves which Telegram-compatible network a client is on.
//
// Loop prevention records a publication against the destination's network, and
// two independent backends can share channel and message numbers, so the
// network has to come from the connection's configuration rather than from its
// name. A client key the configuration does not know has no network and is
// refused rather than guessed.
type networkKeys struct {
	config appconfig.Config
}

// automationSocketPath is where the daemon listens for the workers' automation
// traffic.
//
// It is deliberately not a per-client socket: a worker's own RPC socket is the
// daemon calling into it, while this one runs the other way, and it is shared
// because there is only one database every observation lands in.
func automationSocketPath(cfg appconfig.Config) string {
	return filepath.Join(cfg.Runtime.RunDir, "automation.sock")
}

func (n networkKeys) NetworkKey(clientKey string) (string, bool) {
	cl, ok := n.config.Find(clientKey)
	if !ok {
		return "", false
	}
	return cl.NetworkKey(), true
}

// runWorkerProcess runs exactly one client.
//
// reconnect is the operator's retry interval from runtime.reconnect; it is 0
// when the configuration was not available, which keeps the manager's default.
type accountWorkerMaterial struct {
	Client   appconfig.Client
	Identity worker.AccountIdentity
	Spec     *profile.Spec
}

func loadAccountWorker(ctx context.Context, cfg appconfig.Config, accountID string) (accountWorkerMaterial, error) {
	if cfg.Runtime.DataDir == "" {
		return accountWorkerMaterial{}, errors.New("account worker: the database directory is not configured")
	}
	store, err := channelstore.Open(filepath.Join(cfg.Runtime.DataDir, "channels.db"), channelstore.Options{})
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("open the account database: %w", err)
	}
	defer store.Close()

	account, err := store.AccountForRunner(ctx, accountID)
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("load account %s: %w", accountID, err)
	}
	cl, ok := cfg.Find(account.ServerKey)
	if !ok || !cl.Enabled {
		return accountWorkerMaterial{}, fmt.Errorf("account %s names an unavailable server definition", accountID)
	}
	switch account.NetworkType {
	case channelstore.NetworkTelegram:
		if cl.Type != appconfig.Official || cl.Server != nil {
			return accountWorkerMaterial{}, fmt.Errorf("account %s does not match its official server definition", accountID)
		}
	case channelstore.NetworkCustom:
		if cl.Type != appconfig.Custom || cl.Server == nil {
			return accountWorkerMaterial{}, fmt.Errorf("account %s does not match its custom server definition", accountID)
		}
	default:
		return accountWorkerMaterial{}, fmt.Errorf("account %s has an unknown network type", accountID)
	}

	paths, err := supervisor.AccountPaths(
		cfg.Runtime.RunDir, cfg.Runtime.SessionDir, cfg.Runtime.PeerDir, account.ID,
	)
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("derive account worker paths: %w", err)
	}
	cl.SessionPath = paths.SessionPath
	cl.RPCSocketPath = paths.SocketPath
	cl.PeerCachePath = paths.PeerCachePath

	encrypter, err := cfg.Accounts.Encrypter()
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("configure account session encryption: %w", err)
	}
	box, err := sessionstore.NewAccountBox(sessionstore.AccountBoxConfig{
		Dir:         cfg.Runtime.SessionDir,
		AccountID:   account.ID,
		Encrypter:   encrypter,
		KeyVersion:  account.SessionEncKeyVersion,
		NetworkKey:  account.ServerKey,
		NetworkType: account.NetworkType,
	})
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("open the sealed account session: %w", err)
	}
	currentSession, err := box.LoadSession(ctx)
	switch {
	case errors.Is(err, sessionstore.ErrSessionNotFound):
		if err := box.WriteBox(account.Session); err != nil {
			return accountWorkerMaterial{}, fmt.Errorf("restore the sealed session for account %s: %w", account.ID, err)
		}
	case err != nil:
		return accountWorkerMaterial{}, fmt.Errorf("read the account session for %s: %w", account.ID, err)
	default:
		// The worker's sealed file is flushed by gotd as it evolves. Prefer
		// that current session after a restart, then refresh SQLite's copy so
		// the next restoration has the same durable state.
		sealed, err := encrypter.SealWithAAD(
			string(currentSession), sessionstore.AccountAAD(account.ID, account.SessionEncKeyVersion),
		)
		if err != nil {
			return accountWorkerMaterial{}, fmt.Errorf("seal the current session for account %s: %w", account.ID, err)
		}
		if err := store.UpdateSession(ctx, account.OwnerUserID, account.ID, sealed, account.SessionEncKeyVersion); err != nil {
			return accountWorkerMaterial{}, fmt.Errorf("persist the current session for account %s: %w", account.ID, err)
		}
	}
	spec, err := profile.FromClient(cl)
	if err != nil {
		return accountWorkerMaterial{}, fmt.Errorf("resolve account %s server profile: %w", account.ID, err)
	}
	spec.Session = box

	return accountWorkerMaterial{
		Client: cl,
		Identity: worker.AccountIdentity{
			ID: account.ID, OwnerUserID: account.OwnerUserID, ServerKey: account.ServerKey,
			NetworkType: account.NetworkType, RemoteUserID: account.RemoteUserID,
			SessionRef: paths.SessionPath, PhoneMasked: account.PhoneNumberMasked,
			RemoteUsername: account.RemoteUsername,
		},
		Spec: spec,
	}, nil
}

func runAccountWorkerProcess(
	ctx context.Context,
	accountID string,
	cfg appconfig.Config,
	logger *log.Logger,
	logw io.Writer,
) error {
	material, err := loadAccountWorker(ctx, cfg, accountID)
	if err != nil {
		return err
	}
	verbose := os.Getenv("TELESYNC_DEBUG") != ""
	mgrLog := logw
	if mgrLog != nil && !verbose {
		mgrLog = io.Discard
	}
	peers, err := peerstore.Open(material.Client.PeerCachePath)
	if err != nil {
		return fmt.Errorf("open the account peer cache: %w", err)
	}

	var automationOptions *gotdclient.AutomationOptions
	if cfg.Automation.Enabled {
		client := rpc.NewAutomationClient(automationSocketPath(cfg), cfg.API.RequestTimeout)
		automationOptions = &gotdclient.AutomationOptions{
			Sink:        client,
			State:       recovery.NewStatePersistence(client),
			Checkpoints: recovery.NewCheckpointPersistence(client),
			NetworkKey:  material.Client.NetworkKey(),
		}
	}
	manager := gotdclient.NewManager(material.Spec, gotdclient.ManagerOptions{
		UploadInactivityTimeout: cfg.Runtime.UploadInactivityTimeout,
		AccountID:               material.Identity.ID,
		RemoteUserID:            material.Identity.RemoteUserID,
		Log:                     mgrLog,
		Verbose:                 verbose,
		Peers:                   peers,
		Reconnect:               cfg.Runtime.Reconnect,
		OnEvent: func(format string, args ...any) {
			logger.Printf("telegram: "+format, args...)
		},
		Automation: automationOptions,
	})
	return runtime.RunWorker(ctx, runtime.WorkerOptions{
		Client:  material.Client,
		Account: &material.Identity,
		Manager: manager,
		Listen:  worker.Listen,
		PID:     os.Getpid(),
		Logf:    logger.Printf,
	})
}

func runWorkerProcess(ctx context.Context, cl appconfig.Client, cfg appconfig.Config,
	logger *log.Logger, logw io.Writer) error {

	spec, err := profile.FromClient(cl)
	if err != nil {
		return err
	}

	verbose := os.Getenv("TELESYNC_DEBUG") != ""
	mgrLog := logw
	if mgrLog != nil && !verbose {
		mgrLog = io.Discard
	}
	// The peer store is what lets a numeric channel id be resolved after a
	// restart: MTProto needs the access hash, which only comes from a prior
	// resolve.
	var peers *peerstore.Store
	if cl.PeerCachePath != "" {
		peers, err = peerstore.Open(cl.PeerCachePath)
		if err != nil {
			return fmt.Errorf("open the peer cache: %w", err)
		}
	}

	// The automation bridge is how this worker's update stream reaches the
	// database the daemon owns. The worker keeps no database of its own, so
	// every observation and every counter write crosses this one private
	// socket. With automation off there is no bridge and the update handler
	// stays the no-op it has always been.
	var automationOptions *gotdclient.AutomationOptions
	if cfg.Automation.Enabled {
		client := rpc.NewAutomationClient(automationSocketPath(cfg), cfg.API.RequestTimeout)
		automationOptions = &gotdclient.AutomationOptions{
			Sink:        client,
			State:       recovery.NewStatePersistence(client),
			Checkpoints: recovery.NewCheckpointPersistence(client),
			NetworkKey:  cl.NetworkKey(),
		}
	}

	manager := gotdclient.NewManager(spec, gotdclient.ManagerOptions{
		UploadInactivityTimeout: cfg.Runtime.UploadInactivityTimeout,
		Log:                     mgrLog,
		Verbose:                 verbose,
		Peers:                   peers,
		Reconnect:               cfg.Runtime.Reconnect,
		// Connection transitions go to the log the daemon captures (stderr).
		// They carry the client key and the endpoint, never a credential.
		OnEvent: func(format string, args ...any) {
			logger.Printf("telegram: "+format, args...)
		},
		Automation: automationOptions,
	})

	return runtime.RunWorker(ctx, runtime.WorkerOptions{
		Client:  cl,
		Manager: manager,
		Listen:  worker.Listen,
		PID:     os.Getpid(),
		Logf:    logger.Printf,
	})
}

// runAuth performs the one-time interactive authorization for one client.
func runAuth(ctx context.Context, cl appconfig.Client, logw io.Writer) (login.Result, error) {
	spec, err := profile.FromClient(cl)
	if err != nil {
		return login.Result{}, err
	}
	runner, err := gotdclient.NewLoginForSpec(spec, newTerminalPrompter(), logw)
	if err != nil {
		return login.Result{}, err
	}
	return runner.Login(ctx)
}

// execLauncher starts worker processes with os/exec.
type execLauncher struct{}

func (execLauncher) Start(launch supervisor.Launch) (supervisor.Process, error) {
	if len(launch.Args) == 0 {
		return nil, errors.New("no command to start")
	}
	cmd := exec.Command(launch.Args[0], launch.Args[1:]...)
	// The worker inherits the daemon's environment so app_hash_env and
	// phone_env resolve identically. Output goes to stderr, never stdout.
	cmd.Env = os.Environ()
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &execProcess{cmd: cmd}, nil
}

type execProcess struct{ cmd *exec.Cmd }

func (p *execProcess) Pid() int                   { return p.cmd.Process.Pid }
func (p *execProcess) Wait() error                { return p.cmd.Wait() }
func (p *execProcess) Signal(sig os.Signal) error { return p.cmd.Process.Signal(sig) }
func (p *execProcess) Kill() error                { return p.cmd.Process.Kill() }

// socketProber asks a worker's health endpoint over its Unix socket.
type socketProber struct{ timeout time.Duration }

func (p socketProber) Ready(ctx context.Context, socketPath string) error {
	client := rpc.NewClient(socketPath, p.timeout)
	defer client.Close()
	_, err := client.Health(ctx)
	return err
}

// accountSocketProber requires the ready socket to prove the exact persisted
// account identity. A live socket for another account is never sufficient.
type accountSocketProber struct{ timeout time.Duration }

func (p accountSocketProber) Ready(ctx context.Context, socketPath string) error {
	return socketProber{timeout: p.timeout}.Ready(ctx, socketPath)
}

func (p accountSocketProber) ReadyAccount(
	ctx context.Context,
	socketPath string,
	expected supervisor.AccountMetadata,
) error {
	client := rpc.NewClient(socketPath, p.timeout)
	defer client.Close()
	health, err := client.Health(ctx)
	if err != nil {
		return err
	}
	wantType := ""
	switch expected.NetworkType {
	case channelstore.NetworkTelegram:
		wantType = string(appconfig.Official)
	case channelstore.NetworkCustom:
		wantType = string(appconfig.Custom)
	default:
		return supervisor.ErrAccountIdentityMismatch
	}
	if health.AccountID != expected.AccountID || health.OwnerUserID != expected.OwnerUserID ||
		health.Key != expected.ServerKey || health.Type != wantType {
		return supervisor.ErrAccountIdentityMismatch
	}
	if !health.RPCReady || !health.Authorized || health.State != rpc.StateConnected {
		return errors.New("account worker is not authorized and ready")
	}
	return nil
}
