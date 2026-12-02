package channelcopy

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/automation"
	"github.com/mirza/telesync/internal/automation/publishing"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/editing"
	"github.com/mirza/telesync/internal/rpc"
)

const pageSize = 100

type HistoryWorker interface {
	MessagesBefore(ctx context.Context, channelID int64, beforeID, limit int) (rpc.MessagePage, error)
}

type Worker interface {
	publishing.Worker
	HistoryWorker
}

type WorkerRegistry interface {
	Worker(accountID string) (Worker, bool)
}

type WorkerRegistryFunc func(accountID string) (Worker, bool)

func (f WorkerRegistryFunc) Worker(accountID string) (Worker, bool) { return f(accountID) }

type Publisher interface {
	PublishTelegram(ctx context.Context, actor publishing.Actor, clientKey string, req publishing.Request) (publishing.TelegramResult, error)
}

type Authorizers interface {
	AuthorizerFor(ctx context.Context, userID int64) (*channelstore.Authorizer, error)
}

type Enqueuer interface {
	EnqueueChannelCopy(ctx context.Context, operationID string, runNumber int, destinationChannelID int64, owner automation.Owner) error
}

type Store interface {
	BeginChannelCopyOperation(ctx context.Context, op channelstore.ChannelCopyOperation) (channelstore.ChannelCopyOperation, bool, error)
	ChannelCopyOperation(ctx context.Context, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	ChannelCopyOperationFor(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	ChannelCopyOperationByIdempotency(ctx context.Context, userID int64, sourceAccountID, key string) (channelstore.ChannelCopyOperation, bool, error)
	ListChannelCopyOperations(ctx context.Context, userID int64, filter channelstore.ChannelCopyListFilter) ([]channelstore.ChannelCopyOperation, int, error)
	ChannelCopyOperationsSummary(ctx context.Context, userID int64) (channelstore.ChannelCopySummary, error)
	ChannelCopyItemsPage(ctx context.Context, operationID int64, status string, limit, offset int) ([]channelstore.ChannelCopyItem, int, error)
	RetryFailedChannelCopyItems(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	RestoreFailedChannelCopyRetry(ctx context.Context, operationID int64, runNumber int) error
	ArchiveChannelCopyOperation(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	ChannelCopyMappingsForSource(ctx context.Context, sourceAccountID string, sourceChannelID int64, sourceMessageID int) ([]channelstore.ChannelCopyMapping, error)
	AddChannelCopyItems(ctx context.Context, operationID int64, items []channelstore.ChannelCopyItem) error
	AdvanceChannelCopyDiscoveryCursor(ctx context.Context, operationID int64, currentID, nextID int) error
	MarkChannelCopyDiscoveryComplete(ctx context.Context, operationID int64) error
	ChannelCopyItems(ctx context.Context, operationID int64) ([]channelstore.ChannelCopyItem, error)
	SaveChannelCopyAttemptDiagnostic(ctx context.Context, diagnostic channelstore.ChannelCopyAttemptDiagnostic) error
	LatestChannelCopyAttemptDiagnostic(ctx context.Context, operationID int64, sourceMessageID int) (channelstore.ChannelCopyAttemptDiagnostic, bool, error)
	ChannelCopyAttemptDiagnostics(ctx context.Context, operationID int64, sourceMessageID, limit int) ([]channelstore.ChannelCopyAttemptDiagnostic, error)
	SetChannelCopyItemOutcomes(ctx context.Context, operationID int64, outcomes []channelstore.ChannelCopyItemOutcome) error
	SetChannelCopyOperationState(ctx context.Context, operationID int64, status channelstore.ChannelCopyStatus, errorCode, errorMessage string, nextAttempt *time.Time) error
	StartChannelCopyOperation(ctx context.Context, operationID int64) (bool, error)
	PauseChannelCopyOperation(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	ResumeChannelCopyOperation(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
	RestoreUnknownChannelCopyResume(ctx context.Context, previous channelstore.ChannelCopyOperation, runNumber int) error
	CancelChannelCopyOperation(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error)
}

type Config struct {
	Store       Store
	Workers     WorkerRegistry
	Publisher   Publisher
	Authorizers Authorizers
	Enqueuer    Enqueuer
	Edits       interface {
		Accept(context.Context, publishing.Actor, editing.AcceptInput) (editing.Accepted, error)
	}
	Now        func() time.Time
	RetryDelay time.Duration
	MaxBackoff time.Duration
}

type Service struct {
	store       Store
	workers     WorkerRegistry
	publisher   Publisher
	authorizers Authorizers
	enqueuer    Enqueuer
	edits       interface {
		Accept(context.Context, publishing.Actor, editing.AcceptInput) (editing.Accepted, error)
	}
	now        func() time.Time
	retryDelay time.Duration
	maxBackoff time.Duration
}

type AcceptInput struct {
	UserID                    int64
	SourceAccountID           string
	SourceLocalChannelID      int64
	SourceChannelID           int64
	DestinationAccountID      string
	DestinationLocalChannelID int64
	DestinationChannelID      int64
	Range                     Range
	IdempotencyKey            string
	SourceWorker              HistoryWorker
}

type OperationView struct {
	OperationID               string     `json:"operation_id"`
	Status                    string     `json:"status"`
	Range                     Range      `json:"range"`
	SourceAccountID           string     `json:"source_account_id"`
	SourceLocalChannelID      int64      `json:"source_local_channel_id"`
	SourceChannelID           int64      `json:"source_channel_id"`
	DestinationAccountID      string     `json:"destination_account_id"`
	DestinationLocalChannelID int64      `json:"destination_local_channel_id"`
	DestinationChannelID      int64      `json:"destination_channel_id"`
	SnapshotMaxMessageID      int        `json:"snapshot_max_message_id"`
	DiscoveryComplete         bool       `json:"discovery_complete"`
	TotalItems                int        `json:"total_items"`
	CompletedItems            int        `json:"completed_items"`
	FailedItems               int        `json:"failed_items"`
	UnknownItems              int        `json:"unknown_items"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
	CompletedAt               *time.Time `json:"completed_at,omitempty"`
	ArchivedAt                *time.Time `json:"archived_at,omitempty"`
	LastErrorCode             string     `json:"last_error_code,omitempty"`
	NextAttemptAt             *time.Time `json:"next_attempt_at,omitempty"`
	Items                     []ItemView `json:"items,omitempty"`
}

type ItemView struct {
	SourceMessageID      int                 `json:"source_message_id"`
	DestinationMessageID int                 `json:"destination_message_id,omitempty"`
	SourceDate           string              `json:"source_date,omitempty"`
	MessageType          string              `json:"message_type,omitempty"`
	Status               string              `json:"status"`
	AttemptCount         int                 `json:"attempt_count"`
	LastAttemptAt        *time.Time          `json:"last_attempt_at,omitempty"`
	CopiedAt             *time.Time          `json:"copied_at,omitempty"`
	ErrorCode            string              `json:"error_code,omitempty"`
	ErrorMessage         string              `json:"error_message,omitempty"`
	Diagnostics          *AttemptDiagnostics `json:"diagnostics,omitempty"`
}

type AttemptDiagnostics struct {
	TraceID           string             `json:"trace_id"`
	Attempt           int                `json:"attempt"`
	DeliveryOutcome   string             `json:"delivery_outcome"`
	FailedStage       *string            `json:"failed_stage"`
	LastObservedStage string             `json:"last_observed_stage"`
	ErrorOrigin       *string            `json:"error_origin"`
	ErrorCode         *string            `json:"underlying_error_code"`
	ErrorType         *string            `json:"underlying_error_type"`
	ErrorMessage      *string            `json:"underlying_error_message"`
	StartedAt         time.Time          `json:"started_at"`
	CompletedAt       *time.Time         `json:"completed_at"`
	DurationMS        *int64             `json:"duration_ms"`
	Stages            []DiagnosticStage  `json:"stages"`
	Media             DiagnosticMedia    `json:"media"`
	Delivery          DiagnosticDelivery `json:"delivery"`
}

type DiagnosticStage struct {
	Name        string     `json:"name"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	DurationMS  *int64     `json:"duration_ms"`
	Outcome     string     `json:"outcome"`
}

type DiagnosticMedia struct {
	Type              string `json:"type"`
	MIMEType          string `json:"mime_type,omitempty"`
	DeclaredSizeBytes *int64 `json:"declared_size_bytes"`
	DownloadedBytes   *int64 `json:"downloaded_bytes"`
	UploadedBytes     *int64 `json:"uploaded_bytes"`
}

type DiagnosticDelivery struct {
	PublishInvocationStarted  *bool `json:"publish_invocation_started"`
	PublishRequestTransmitted *bool `json:"publish_request_transmitted"`
	TelegramResponseReceived  *bool `json:"telegram_response_received"`
	TelegramAcknowledged      *bool `json:"telegram_acknowledged"`
	DestinationMessageID      *int  `json:"destination_message_id"`
}

type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func New(cfg Config) *Service {
	now := cfg.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	retryDelay := cfg.RetryDelay
	if retryDelay <= 0 {
		retryDelay = 10 * time.Second
	}
	maxBackoff := cfg.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = 15 * time.Minute
	}
	return &Service{
		store: cfg.Store, workers: cfg.Workers, publisher: cfg.Publisher,
		authorizers: cfg.Authorizers, enqueuer: cfg.Enqueuer, now: now,
		edits:      cfg.Edits,
		retryDelay: retryDelay, maxBackoff: maxBackoff,
	}
}

// SetEditAcceptor wires the shared durable native-edit service after runtime
// staging has been initialized.
func (s *Service) SetEditAcceptor(edits interface {
	Accept(context.Context, publishing.Actor, editing.AcceptInput) (editing.Accepted, error)
}) {
	if s != nil {
		s.edits = edits
	}
}

// PropagateSourceEdit enqueues an idempotent native edit for each confirmed
// destination mapping. Each destination gets its own operation and retry state.
func (s *Service) PropagateSourceEdit(ctx context.Context, event automation.MessageEvent) error {
	mappings, err := s.store.ChannelCopyMappingsForSource(ctx, event.AccountID, event.TelegramChannelID, int(event.MessageID))
	if err != nil {
		return err
	}
	if len(mappings) == 0 {
		return nil
	}
	if s.edits == nil {
		return errors.New("channelcopy: message editing is unavailable")
	}
	for _, mapping := range mappings {
		keyHash := sha256.Sum256([]byte(mapping.Operation.PublicID + "\x00" + event.ID))
		key := "source-edit-" + hex.EncodeToString(keyHash[:])
		actor := publishing.Actor{UserID: mapping.Operation.UserID, AccountID: mapping.Operation.DestinationAccountID}
		_, err := s.edits.Accept(ctx, actor, editing.AcceptInput{
			ClientKey:            mapping.Operation.DestinationAccountID,
			DestinationChannelID: mapping.Operation.DestinationChannelID,
			TargetMessageID:      int64(mapping.Item.DestinationMessageID),
			IdempotencyKey:       key,
			KeepMedia:            event.Payload.Message.Media != nil,
			Request: publishing.DirectSendRequest{
				Text:     event.Payload.Message.Text,
				Entities: event.Payload.Message.Entities,
				Options:  publishing.RequestOptions{},
			},
		})
		if err != nil {
			return fmt.Errorf("channelcopy: enqueue source edit %d -> %d: %w",
				event.MessageID, mapping.Item.DestinationMessageID, err)
		}
	}
	return nil
}

// Accept snapshots the source's current highest message ID, persists the
// operation, and durably queues its first run. Later messages above that ID are
// excluded even when discovery starts after acceptance.
func (s *Service) Accept(ctx context.Context, in AcceptInput) (channelstore.ChannelCopyOperation, bool, error) {
	if err := in.Range.Validate(); err != nil {
		return channelstore.ChannelCopyOperation{}, false, &Error{400, "invalid_input", err.Error()}
	}
	if in.UserID <= 0 || strings.TrimSpace(in.SourceAccountID) == "" ||
		strings.TrimSpace(in.DestinationAccountID) == "" || in.SourceLocalChannelID <= 0 ||
		in.DestinationLocalChannelID <= 0 || in.SourceChannelID <= 0 ||
		in.DestinationChannelID <= 0 || in.SourceWorker == nil {
		return channelstore.ChannelCopyOperation{}, false, &Error{400, "invalid_input", "Source, destination and range are required."}
	}
	key := strings.TrimSpace(in.IdempotencyKey)
	if len(key) > 200 {
		return channelstore.ChannelCopyOperation{}, false, &Error{400, "invalid_input", "Idempotency-Key must be at most 200 characters."}
	}
	fingerprint, err := requestFingerprint(in)
	if err != nil {
		return channelstore.ChannelCopyOperation{}, false, err
	}
	if key != "" {
		existing, found, err := s.store.ChannelCopyOperationByIdempotency(ctx, in.UserID, in.SourceAccountID, key)
		if err != nil {
			return channelstore.ChannelCopyOperation{}, false, storeError(err)
		}
		if found {
			if existing.RequestFingerprint != fingerprint {
				return channelstore.ChannelCopyOperation{}, false, &Error{409, publishing.CodePublishConflict, "This idempotency key was already used for a different copy request."}
			}
			if existing.Status == channelstore.ChannelCopyQueued {
				if err := s.enqueue(ctx, existing); err != nil {
					return channelstore.ChannelCopyOperation{}, false, err
				}
			}
			return existing, false, nil
		}
	}

	page, err := in.SourceWorker.MessagesBefore(ctx, in.SourceChannelID, 0, pageSize)
	if err != nil {
		return channelstore.ChannelCopyOperation{}, false, workerError(err)
	}
	snapshot := 0
	for _, message := range page.Messages {
		if message.ID > snapshot {
			snapshot = message.ID
		}
	}
	rangeJSON, err := json.Marshal(in.Range)
	if err != nil {
		return channelstore.ChannelCopyOperation{}, false, &Error{500, "store_error", "The copy range could not be recorded."}
	}
	op, created, err := s.store.BeginChannelCopyOperation(ctx, channelstore.ChannelCopyOperation{
		UserID: in.UserID, SourceAccountID: in.SourceAccountID,
		SourceLocalChannelID: in.SourceLocalChannelID, SourceChannelID: in.SourceChannelID,
		DestinationAccountID:      in.DestinationAccountID,
		DestinationLocalChannelID: in.DestinationLocalChannelID,
		DestinationChannelID:      in.DestinationChannelID, RangeJSON: string(rangeJSON),
		SnapshotMaxMessageID: snapshot, IdempotencyKey: key, RequestFingerprint: fingerprint,
	})
	if err != nil {
		if errors.Is(err, channelstore.ErrChannelCopyIdempotencyConflict) {
			return channelstore.ChannelCopyOperation{}, false, &Error{409, publishing.CodePublishConflict, "This idempotency key was already used for a different copy request."}
		}
		return channelstore.ChannelCopyOperation{}, false, storeError(err)
	}
	if err := s.enqueue(ctx, op); err != nil {
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyFailed, "copy_queue_unavailable",
			"The copy could not be scheduled.", nil)
		return channelstore.ChannelCopyOperation{}, false, err
	}
	return op, created, nil
}

func requestFingerprint(in AcceptInput) (string, error) {
	raw, err := json.Marshal(struct {
		UserID                    int64
		SourceAccountID           string
		SourceLocalChannelID      int64
		SourceChannelID           int64
		DestinationAccountID      string
		DestinationLocalChannelID int64
		DestinationChannelID      int64
		Range                     Range
	}{
		in.UserID, in.SourceAccountID, in.SourceLocalChannelID, in.SourceChannelID,
		in.DestinationAccountID, in.DestinationLocalChannelID, in.DestinationChannelID, in.Range,
	})
	if err != nil {
		return "", fmt.Errorf("channelcopy: fingerprint request: %w", err)
	}
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%x", sum[:]), nil
}

func (s *Service) enqueue(ctx context.Context, op channelstore.ChannelCopyOperation) error {
	if s.enqueuer == nil {
		return &Error{503, "copy_queue_unavailable", "The durable copy queue is unavailable."}
	}
	if err := s.enqueuer.EnqueueChannelCopy(ctx, op.PublicID, op.RunNumber, op.DestinationChannelID,
		automation.Owner{OwnerUserID: op.UserID, AccountID: op.DestinationAccountID}); err != nil {
		return &Error{503, "copy_queue_unavailable", "The copy could not be scheduled."}
	}
	return nil
}

func (s *Service) Status(ctx context.Context, userID int64, publicID string) (OperationView, channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.ChannelCopyOperationFor(ctx, userID, publicID)
	if err != nil || !found {
		return OperationView{}, channelstore.ChannelCopyOperation{}, found, err
	}
	view, err := s.view(ctx, op)
	return view, op, err == nil, err
}

// Detail returns durable job metadata without loading the complete item set.
func (s *Service) Detail(ctx context.Context, userID int64, publicID string) (OperationView, channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.ChannelCopyOperationFor(ctx, userID, publicID)
	if err != nil || !found {
		return OperationView{}, channelstore.ChannelCopyOperation{}, found, err
	}
	view, err := s.header(op)
	return view, op, err == nil, err
}

func (s *Service) header(op channelstore.ChannelCopyOperation) (OperationView, error) {
	var ran Range
	if err := json.Unmarshal([]byte(op.RangeJSON), &ran); err != nil {
		return OperationView{}, fmt.Errorf("channelcopy: decode stored range: %w", err)
	}
	return OperationView{
		OperationID: op.PublicID, Status: string(op.Status), Range: ran,
		SourceAccountID: op.SourceAccountID, SourceLocalChannelID: op.SourceLocalChannelID,
		SourceChannelID:      op.SourceChannelID,
		DestinationAccountID: op.DestinationAccountID, DestinationLocalChannelID: op.DestinationLocalChannelID,
		DestinationChannelID: op.DestinationChannelID,
		SnapshotMaxMessageID: op.SnapshotMaxMessageID, TotalItems: op.TotalItems,
		DiscoveryComplete: op.DiscoveryComplete,
		CompletedItems:    op.CompletedItems, FailedItems: op.FailedItems,
		UnknownItems: op.UnknownItems, LastErrorCode: op.LastErrorCode,
		CreatedAt: op.CreatedAt, UpdatedAt: op.UpdatedAt, CompletedAt: op.CompletedAt,
		ArchivedAt:    op.ArchivedAt,
		NextAttemptAt: op.NextAttemptAt,
	}, nil
}

func (s *Service) view(ctx context.Context, op channelstore.ChannelCopyOperation) (OperationView, error) {
	view, err := s.header(op)
	if err != nil {
		return OperationView{}, err
	}
	items, err := s.store.ChannelCopyItems(ctx, op.ID)
	if err != nil {
		return OperationView{}, err
	}
	view.Items = make([]ItemView, 0, len(items))
	for _, item := range items {
		itemView := ItemView{
			SourceMessageID:      item.SourceMessageID,
			DestinationMessageID: item.DestinationMessageID,
			MessageType:          item.MessageType, Status: string(item.Status), AttemptCount: item.AttemptCount,
			LastAttemptAt: item.LastAttemptAt, CopiedAt: item.CopiedAt,
			ErrorCode: item.LastErrorCode, ErrorMessage: item.LastErrorMessage,
		}
		if !item.SourceDate.IsZero() {
			itemView.SourceDate = item.SourceDate.UTC().Format(time.RFC3339)
		}
		view.Items = append(view.Items, itemView)
	}
	return view, nil
}

func (s *Service) List(ctx context.Context, userID int64, filter channelstore.ChannelCopyListFilter) ([]OperationView, int, error) {
	operations, total, err := s.store.ListChannelCopyOperations(ctx, userID, filter)
	if err != nil {
		return nil, 0, err
	}
	out := make([]OperationView, 0, len(operations))
	for _, op := range operations {
		view, err := s.header(op)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, view)
	}
	return out, total, nil
}

func (s *Service) Summary(ctx context.Context, userID int64) (channelstore.ChannelCopySummary, error) {
	return s.store.ChannelCopyOperationsSummary(ctx, userID)
}

func (s *Service) Items(ctx context.Context, userID int64, publicID, status string, limit, offset int) ([]ItemView, int, bool, error) {
	op, found, err := s.store.ChannelCopyOperationFor(ctx, userID, publicID)
	if err != nil || !found {
		return nil, 0, found, err
	}
	items, total, err := s.store.ChannelCopyItemsPage(ctx, op.ID, status, limit, offset)
	if err != nil {
		return nil, 0, true, err
	}
	out := make([]ItemView, 0, len(items))
	for _, item := range items {
		view := ItemView{
			SourceMessageID: item.SourceMessageID, DestinationMessageID: item.DestinationMessageID,
			Status: string(item.Status), AttemptCount: item.AttemptCount,
			MessageType: item.MessageType, LastAttemptAt: item.LastAttemptAt, CopiedAt: item.CopiedAt,
			ErrorCode: item.LastErrorCode, ErrorMessage: item.LastErrorMessage,
		}
		if diagnostic, found, err := s.store.LatestChannelCopyAttemptDiagnostic(ctx, op.ID, item.SourceMessageID); err != nil {
			return nil, 0, true, err
		} else if found {
			var decoded AttemptDiagnostics
			if err := json.Unmarshal([]byte(diagnostic.DiagnosticsJSON), &decoded); err == nil {
				view.Diagnostics = &decoded
			}
		}
		if !item.SourceDate.IsZero() {
			view.SourceDate = item.SourceDate.UTC().Format(time.RFC3339)
		}
		out = append(out, view)
	}
	return out, total, true, nil
}

// AttemptDiagnostics returns the newest bounded diagnostic history for an
// owned copy item. Missing historical records are represented by an empty list.
func (s *Service) AttemptDiagnostics(ctx context.Context, userID int64, publicID string,
	sourceMessageID, limit int) ([]AttemptDiagnostics, bool, error) {
	op, found, err := s.store.ChannelCopyOperationFor(ctx, userID, publicID)
	if err != nil || !found {
		return nil, found, err
	}
	records, err := s.store.ChannelCopyAttemptDiagnostics(ctx, op.ID, sourceMessageID, limit)
	if err != nil {
		return nil, true, err
	}
	out := make([]AttemptDiagnostics, 0, len(records))
	for _, record := range records {
		var diagnostic AttemptDiagnostics
		if err := json.Unmarshal([]byte(record.DiagnosticsJSON), &diagnostic); err != nil {
			return nil, true, fmt.Errorf("decode persisted copy diagnostics: %w", err)
		}
		out = append(out, diagnostic)
	}
	return out, true, nil
}

func (s *Service) Pause(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.PauseChannelCopyOperation(ctx, userID, publicID)
	if err != nil || !found {
		return op, found, err
	}
	if op.Status != channelstore.ChannelCopyPaused {
		return op, true, &Error{409, "copy_state_conflict", "Only an active copy can be paused."}
	}
	return op, true, nil
}

func (s *Service) Resume(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error) {
	before, beforeFound, err := s.store.ChannelCopyOperationFor(ctx, userID, publicID)
	if err != nil || !beforeFound {
		return before, beforeFound, err
	}
	op, found, err := s.store.ResumeChannelCopyOperation(ctx, userID, publicID)
	if errors.Is(err, channelstore.ErrChannelCopyOperationStateConflict) {
		return op, true, &Error{409, "copy_state_conflict", "Only a paused copy or an unknown copy with pending messages can be resumed."}
	}
	if err != nil || !found {
		return op, found, err
	}
	if op.Status != channelstore.ChannelCopyQueued {
		return op, true, &Error{409, "copy_state_conflict", "Only a paused copy or an unknown copy with pending messages can be resumed."}
	}
	if err := s.enqueue(ctx, op); err != nil {
		if before.Status == channelstore.ChannelCopyUnknown {
			_ = s.store.RestoreUnknownChannelCopyResume(ctx, before, op.RunNumber)
		} else {
			_, _, _ = s.store.PauseChannelCopyOperation(ctx, userID, publicID)
		}
		return channelstore.ChannelCopyOperation{}, false, err
	}
	return op, true, nil
}

func (s *Service) Cancel(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.CancelChannelCopyOperation(ctx, userID, publicID)
	if err == nil && found && op.Status != channelstore.ChannelCopyCanceled {
		return op, true, &Error{409, "copy_state_conflict", "This copy is already terminal."}
	}
	return op, found, err
}

func (s *Service) RetryFailures(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.RetryFailedChannelCopyItems(ctx, userID, publicID)
	if err != nil || !found {
		if errors.Is(err, channelstore.ErrChannelCopyOperationStateConflict) {
			return op, true, &Error{409, "copy_state_conflict", "Only confirmed failures in a partially failed copy can be retried."}
		}
		return op, found, err
	}
	if err := s.enqueue(ctx, op); err != nil {
		_ = s.store.RestoreFailedChannelCopyRetry(ctx, op.ID, op.RunNumber)
		return channelstore.ChannelCopyOperation{}, false, err
	}
	return op, true, nil
}

func (s *Service) Archive(ctx context.Context, userID int64, publicID string) (channelstore.ChannelCopyOperation, bool, error) {
	op, found, err := s.store.ArchiveChannelCopyOperation(ctx, userID, publicID)
	if errors.Is(err, channelstore.ErrChannelCopyOperationStateConflict) {
		return op, true, &Error{409, "copy_state_conflict", "Only a terminal copy can be archived."}
	}
	return op, found, err
}

// Execute is the durable queue handler. Its account binding is validated
// against the operation before it resolves either worker.
func (s *Service) Execute(ctx context.Context, job automation.Job) error {
	operationID, run, ok := parseRunEvent(job.EventID)
	if !ok {
		return &automation.JobError{Code: "copy_operation_invalid", Message: "The copy job is invalid."}
	}
	op, found, err := s.store.ChannelCopyOperation(ctx, operationID)
	if err != nil {
		return &automation.JobError{Code: "copy_store_error", Message: "The copy operation could not be read.", Retryable: true}
	}
	if !found {
		return nil
	}
	if job.Owner.OwnerUserID != op.UserID || job.Owner.AccountID != op.DestinationAccountID ||
		job.TargetID != op.DestinationChannelID || run != op.RunNumber {
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyFailed,
			"copy_owner_mismatch", "The copy could not be run under its recorded destination account.", nil)
		return nil
	}
	if isTerminal(op.Status) || op.Status == channelstore.ChannelCopyPaused {
		return nil
	}
	started, err := s.store.StartChannelCopyOperation(ctx, op.ID)
	if err != nil {
		return &automation.JobError{Code: "copy_store_error", Message: "The copy could not be started.", Retryable: true}
	}
	if !started {
		return nil
	}
	if s.workers == nil {
		return s.retryOperation(ctx, job, op, nil, "worker_unavailable")
	}
	sourceWorker, ok := s.workers.Worker(op.SourceAccountID)
	if !ok {
		return s.retryOperation(ctx, job, op, nil, "worker_unavailable")
	}
	auth, err := s.authorizers.AuthorizerFor(ctx, op.UserID)
	if err != nil {
		return s.retryOperation(ctx, job, op, err, "authorization_unavailable")
	}
	if auth == nil || !auth.Global(channelstore.PermissionContentPublish) {
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyFailed,
			"publish_forbidden", "Publishing permission is required to continue this copy.", nil)
		return nil
	}
	actor := publishing.Actor{UserID: op.UserID, AccountID: op.DestinationAccountID, Auth: auth}
	if !op.DiscoveryComplete {
		if err := s.discover(ctx, sourceWorker, op); err != nil {
			if errors.Is(err, errCopyInterrupted) {
				return nil
			}
			return s.retryOperation(ctx, job, op, err, copyErrorCode(err))
		}
		if err := s.store.MarkChannelCopyDiscoveryComplete(ctx, op.ID); err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_store_error")
		}
	}
	inFlight, _, err := s.store.ChannelCopyItemsPage(ctx, op.ID, string(channelstore.ChannelCopyItemSending), 100, 0)
	if err != nil {
		return s.retryOperation(ctx, job, op, err, "copy_store_error")
	}
	if len(inFlight) > 0 {
		if err := s.setGroupOutcome(ctx, op, inFlight, nil, channelstore.ChannelCopyItemUnknown,
			publishing.CodePublishUnknown); err != nil {
			return &automation.JobError{
				Code: "copy_store_error", Message: "The uncertain copy result could not be recorded.",
				Retryable: true,
			}
		}
	}
	if err := s.copyItems(ctx, job, actor, op); err != nil {
		return err
	}
	latest, found, err := s.store.ChannelCopyOperation(ctx, op.PublicID)
	if err != nil || !found {
		return &automation.JobError{Code: "copy_store_error", Message: "The copy result could not be recorded.", Retryable: true}
	}
	if latest.Status == channelstore.ChannelCopyPaused || latest.Status == channelstore.ChannelCopyCanceled {
		return nil
	}
	switch {
	case latest.UnknownItems > 0:
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyUnknown,
			"publish_outcome_unknown", "A destination delivery may have succeeded; this copy will not retry it automatically.", nil)
	case latest.FailedItems > 0:
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyPartialFailure,
			"copy_items_failed", "Some messages could not be copied.", nil)
	default:
		_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyCompleted, "", "", nil)
	}
	return nil
}

var errCopyInterrupted = errors.New("channelcopy: execution paused or canceled")

func (s *Service) discover(ctx context.Context, worker Worker, op channelstore.ChannelCopyOperation) error {
	var ran Range
	if err := json.Unmarshal([]byte(op.RangeJSON), &ran); err != nil {
		return err
	}
	beforeID := op.DiscoveryBeforeID
	for {
		current, found, err := s.store.ChannelCopyOperation(ctx, op.PublicID)
		if err != nil {
			return err
		}
		if !found || current.Status == channelstore.ChannelCopyPaused ||
			current.Status == channelstore.ChannelCopyCanceled {
			return errCopyInterrupted
		}
		page, err := worker.MessagesBefore(ctx, op.SourceChannelID, beforeID, pageSize)
		if err != nil {
			return workerError(err)
		}
		if len(page.Messages) == 0 {
			return nil
		}
		items := make([]channelstore.ChannelCopyItem, 0, len(page.Messages))
		minID := 0
		pageOldestDate := time.Time{}
		allBeforeStart := len(page.Messages) > 0
		previousID := 0
		for _, message := range page.Messages {
			if message.ID <= 0 || (previousID > 0 && message.ID >= previousID) ||
				(beforeID > 0 && message.ID >= beforeID) {
				return fmt.Errorf("channelcopy: Telegram history page did not advance below cursor %d", beforeID)
			}
			previousID = message.ID
			if minID == 0 || message.ID < minID {
				minID = message.ID
			}
			if !message.Date.IsZero() && (pageOldestDate.IsZero() || message.Date.Before(pageOldestDate)) {
				pageOldestDate = message.Date
			}
			if message.Date.IsZero() || !message.Date.Before(ran.StartAt) {
				allBeforeStart = false
			}
			if !ran.Contains(message, op.SnapshotMaxMessageID) {
				continue
			}
			payload, err := json.Marshal(message)
			if err != nil {
				return err
			}
			items = append(items, channelstore.ChannelCopyItem{
				SourceMessageID: message.ID, GroupedID: message.GroupedID,
				Status:   channelstore.ChannelCopyItemPending,
				RandomID: stableRandomID(op.PublicID, message.ID), SourcePayload: string(payload),
				SourceDate: message.Date.UTC(), MessageType: copyMessageType(message),
			})
		}
		if err := s.store.AddChannelCopyItems(ctx, op.ID, items); err != nil {
			return err
		}
		if ran.Kind == RangeMessageIDs && minID > 0 && minID < ran.StartID {
			return nil
		}
		if ran.Kind == RangeDates && allBeforeStart && !pageOldestDate.IsZero() {
			return nil
		}
		if !page.Page.HasMore {
			return nil
		}
		if minID <= 0 {
			return fmt.Errorf("channelcopy: history page has no usable message cursor")
		}
		if err := s.store.AdvanceChannelCopyDiscoveryCursor(ctx, op.ID, beforeID, minID); err != nil {
			return err
		}
		beforeID = minID
	}
}

func (s *Service) copyItems(ctx context.Context, job automation.Job, actor publishing.Actor,
	op channelstore.ChannelCopyOperation) error {
	const batchSize = 100
	offset := 0
	for {
		items, total, err := s.store.ChannelCopyItemsPage(ctx, op.ID, "", batchSize, offset)
		if err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_store_error")
		}
		if len(items) == 0 {
			return nil
		}
		// Native Telegram albums are small, but a page boundary can still split
		// one. Extend this batch through the complete final grouped_id before
		// sending so an album is never divided across independent publishes.
		for len(items) == batchSize && items[len(items)-1].GroupedID != "" {
			next, _, err := s.store.ChannelCopyItemsPage(ctx, op.ID, "", 1, offset+len(items))
			if err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_store_error")
			}
			if len(next) == 0 || next[0].GroupedID != items[len(items)-1].GroupedID {
				break
			}
			items = append(items, next[0])
		}
		if err := s.copyItemBatch(ctx, job, actor, op, items); err != nil {
			return err
		}
		offset += len(items)
		if offset >= total {
			return nil
		}
	}
}

func (s *Service) copyItemBatch(ctx context.Context, job automation.Job, actor publishing.Actor,
	op channelstore.ChannelCopyOperation, items []channelstore.ChannelCopyItem) error {
	for i := 0; i < len(items); {
		current, found, err := s.store.ChannelCopyOperation(ctx, op.PublicID)
		if err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_store_error")
		}
		if !found || current.Status == channelstore.ChannelCopyPaused ||
			current.Status == channelstore.ChannelCopyCanceled || current.Status == channelstore.ChannelCopyUnknown {
			return nil
		}
		first := items[i]
		groupEnd := i + 1
		if first.GroupedID != "" {
			for groupEnd < len(items) && items[groupEnd].GroupedID == first.GroupedID {
				groupEnd++
			}
		}
		group := items[i:groupEnd]
		active := make([]channelstore.ChannelCopyItem, 0, len(group))
		messages := make([]rpc.Message, 0, len(group))
		for _, item := range group {
			if item.Status == channelstore.ChannelCopyItemSent || item.Status == channelstore.ChannelCopyItemFailed ||
				item.Status == channelstore.ChannelCopyItemUnknown {
				continue
			}
			var message rpc.Message
			if err := json.Unmarshal([]byte(item.SourcePayload), &message); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_store_error")
			}
			active = append(active, item)
			messages = append(messages, message)
		}
		if len(active) == 0 {
			i = groupEnd
			continue
		}
		if len(messages) == 0 || (strings.TrimSpace(messages[0].Text) == "" && messages[0].Media == nil && len(messages) == 1) {
			if err := s.failItems(ctx, op, active, "copy_unsupported", "This message type has no supported text or media content."); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_store_error")
			}
			i = groupEnd
			continue
		}
		req := requestFor(op, messages)
		req.RandomIDs = make(map[int]int64, len(active))
		for _, item := range active {
			req.RandomIDs[item.SourceMessageID] = item.RandomID
		}
		req.RandomID = req.RandomIDs[req.Source.MessageID]
		attemptStarted := s.now().UTC()
		traceID, err := newAttemptTraceID()
		if err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
		}
		sending := make([]channelstore.ChannelCopyItemOutcome, 0, len(active))
		for _, item := range active {
			sending = append(sending, channelstore.ChannelCopyItemOutcome{
				SourceMessageID: item.SourceMessageID, Status: channelstore.ChannelCopyItemSending,
			})
		}
		if err := s.store.SetChannelCopyItemOutcomes(ctx, op.ID, sending); err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_store_error")
		}
		publishStarted := s.now().UTC()
		attemptCtx := rpc.WithPublishingTraceID(ctx, traceID)
		if err := s.saveAttemptDiagnostics(attemptCtx, op, active, messages, traceID, attemptStarted, publishStarted,
			"not_attempted", "publishing_call", nil, nil, nil, nil); err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
		}
		result, publishErr := s.publisher.PublishTelegram(attemptCtx, actor, "", req)
		if publishErr != nil {
			code := publishing.CodeOf(publishErr)
			failedStage := diagnosticFailureStage(code, publishErr)
			if code == publishing.CodePublishUnknown {
				if err := s.setGroupOutcome(ctx, op, active, nil, channelstore.ChannelCopyItemUnknown,
					publishing.CodePublishUnknown); err != nil {
					return s.retryOperation(ctx, job, op, err, "copy_store_error")
				}
				if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
					"unknown", failedStage, publishErr, nil, nil, nil); err != nil {
					return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
				}
				i = groupEnd
				continue
			}
			if retryablePublish(code) {
				if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
					"not_sent", failedStage, publishErr, nil, nil, nil); err != nil {
					return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
				}
				return s.retryOperation(ctx, job, op, publishErr, code, active)
			}
			if err := s.setGroupOutcome(ctx, op, active, nil, channelstore.ChannelCopyItemFailed, code); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_store_error")
			}
			if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
				"not_sent", failedStage, publishErr, nil, nil, nil); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
			}
			i = groupEnd
			continue
		}
		destinations := make([]int, 0, len(active))
		if len(active) > 1 {
			if len(result.Messages) != len(active) {
				if err := s.setGroupOutcome(ctx, op, active, nil, channelstore.ChannelCopyItemUnknown,
					publishing.CodePublishUnknown); err != nil {
					return s.retryOperation(ctx, job, op, err, "copy_store_error")
				}
				cause := errors.New("destination_message_id_missing")
				if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
					"unknown", "destination_message_id_extract", cause, nil, nil, nil); err != nil {
					return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
				}
				i = groupEnd
				continue
			}
			for _, message := range result.Messages {
				destinations = append(destinations, message.ID)
			}
		} else if result.Message != nil {
			destinations = append(destinations, result.Message.ID)
		}
		if len(destinations) != len(active) {
			if err := s.setGroupOutcome(ctx, op, active, nil, channelstore.ChannelCopyItemUnknown,
				publishing.CodePublishUnknown); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_store_error")
			}
			cause := errors.New("destination_message_id_missing")
			if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
				"unknown", "destination_message_id_extract", cause, nil, nil, nil); err != nil {
				return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
			}
			i = groupEnd
			continue
		}
		if err := s.setGroupOutcome(ctx, op, active, destinations, channelstore.ChannelCopyItemSent, ""); err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_store_error")
		}
		var confirmedDestinationID *int
		if len(destinations) == 1 {
			confirmedDestinationID = intPtr(destinations[0])
		}
		if err := s.saveAttemptDiagnostics(ctx, op, active, messages, traceID, attemptStarted, publishStarted,
			"sent", "", nil, boolPtr(true), boolPtr(true), confirmedDestinationID); err != nil {
			return s.retryOperation(ctx, job, op, err, "copy_diagnostics_error")
		}
		i = groupEnd
	}
	return nil
}

func requestFor(op channelstore.ChannelCopyOperation, messages []rpc.Message) publishing.Request {
	primary := messages[0]
	req := publishing.Request{
		Source: publishing.RequestSource{LocalChannelID: op.SourceLocalChannelID, MessageID: primary.ID},
		Destination: publishing.RequestDestination{
			AccountID: op.DestinationAccountID, ChannelID: strconv.FormatInt(op.DestinationChannelID, 10),
		},
		Content: publishing.RequestContent{Text: primary.Text, Entities: primary.Entities},
		Media:   publishing.RequestMedia{Mode: publishing.MediaPreserveSource},
	}
	if len(messages) > 1 {
		req.Source.MessageIDs = make([]int, 0, len(messages))
		for _, message := range messages {
			req.Source.MessageIDs = append(req.Source.MessageIDs, message.ID)
		}
	}
	req.IdempotencyKey = fmt.Sprintf("channel-copy:%s:%d", op.PublicID, primary.ID)
	return req
}

func (s *Service) failItems(ctx context.Context, op channelstore.ChannelCopyOperation,
	items []channelstore.ChannelCopyItem, code, message string) error {
	outcomes := make([]channelstore.ChannelCopyItemOutcome, 0, len(items))
	for _, item := range items {
		outcomes = append(outcomes, channelstore.ChannelCopyItemOutcome{
			SourceMessageID: item.SourceMessageID, Status: channelstore.ChannelCopyItemFailed,
			ErrorCode: code, ErrorMessage: message,
		})
	}
	return s.store.SetChannelCopyItemOutcomes(ctx, op.ID, outcomes)
}

func (s *Service) setGroupOutcome(ctx context.Context, op channelstore.ChannelCopyOperation,
	items []channelstore.ChannelCopyItem, destinationIDs []int, status channelstore.ChannelCopyItemStatus, code string) error {
	outcomes := make([]channelstore.ChannelCopyItemOutcome, 0, len(items))
	for i, item := range items {
		out := channelstore.ChannelCopyItemOutcome{
			SourceMessageID: item.SourceMessageID, Status: status, ErrorCode: code,
		}
		if status == channelstore.ChannelCopyItemSent {
			out.DestinationMessageID = destinationIDs[i]
		} else if status == channelstore.ChannelCopyItemFailed {
			out.ErrorMessage = "This message could not be copied."
		} else if status == channelstore.ChannelCopyItemUnknown {
			out.ErrorMessage = "The destination result is uncertain; it will not be resent automatically."
		}
		outcomes = append(outcomes, out)
	}
	return s.store.SetChannelCopyItemOutcomes(ctx, op.ID, outcomes)
}

func newAttemptTraceID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", fmt.Errorf("generate publishing trace id: %w", err)
	}
	return hex.EncodeToString(bytes[:]), nil
}

func (s *Service) saveAttemptDiagnostics(ctx context.Context, op channelstore.ChannelCopyOperation,
	items []channelstore.ChannelCopyItem, messages []rpc.Message, traceID string, started, publishStarted time.Time,
	deliveryOutcome, stage string, cause error, transmitted, acknowledged *bool, destinationID *int) error {
	now := s.now().UTC()
	finished := cause != nil || deliveryOutcome == "sent" || deliveryOutcome == "not_sent" ||
		(deliveryOutcome == "unknown" && stage != "publishing_call")
	diagnostic := AttemptDiagnostics{
		TraceID: traceID, DeliveryOutcome: deliveryOutcome, LastObservedStage: "queue_item_claim",
		StartedAt: started, Stages: []DiagnosticStage{},
		Delivery: DiagnosticDelivery{
			PublishInvocationStarted:  publishInvocationEvidence(deliveryOutcome, stage),
			PublishRequestTransmitted: transmitted,
			TelegramResponseReceived:  acknowledged,
			TelegramAcknowledged:      acknowledged,
			DestinationMessageID:      destinationID,
		},
	}
	if len(items) > 0 {
		diagnostic.Attempt = items[0].AttemptCount + 1
	}
	if len(messages) > 0 && messages[0].Media != nil {
		media := messages[0].Media
		diagnostic.Media.Type = media.Type
		diagnostic.Media.MIMEType = media.MimeType
		if media.Size > 0 {
			diagnostic.Media.DeclaredSizeBytes = int64Ptr(media.Size)
		}
	}
	claimDuration := publishStarted.Sub(started).Milliseconds()
	diagnostic.Stages = append(diagnostic.Stages, DiagnosticStage{
		Name: "queue_item_claim", StartedAt: started, CompletedAt: &publishStarted,
		DurationMS: &claimDuration, Outcome: "completed",
	})
	if finished {
		pubStage := DiagnosticStage{Name: "publishing_call", StartedAt: publishStarted}
		completed := now
		duration := completed.Sub(started).Milliseconds()
		publishDuration := completed.Sub(publishStarted).Milliseconds()
		diagnostic.CompletedAt = &completed
		diagnostic.DurationMS = &duration
		diagnostic.LastObservedStage = stage
		pubStage.CompletedAt = &completed
		pubStage.DurationMS = &publishDuration
		if cause != nil {
			pubStage.Outcome = "failed"
			origin := diagnosticOrigin(stage)
			diagnostic.FailedStage = &stage
			diagnostic.ErrorOrigin = &origin
			diagnostic.ErrorType = stringPtr(reflect.TypeOf(technicalCause(cause)).String())
			code, safeMessage := safeTechnicalError(cause)
			diagnostic.ErrorCode = &code
			diagnostic.ErrorMessage = &safeMessage
		} else {
			pubStage.Outcome = deliveryOutcome
		}
		diagnostic.Stages = append(diagnostic.Stages, pubStage)
	}
	for _, item := range items {
		itemDiagnostic := diagnostic
		itemDiagnostic.Attempt = item.AttemptCount + 1
		encoded, err := json.Marshal(itemDiagnostic)
		if err != nil {
			return fmt.Errorf("encode publishing diagnostics: %w", err)
		}
		record := channelstore.ChannelCopyAttemptDiagnostic{
			OperationID: op.ID, SourceMessageID: item.SourceMessageID,
			AttemptNumber: item.AttemptCount + 1, TraceID: traceID,
			StartedAt: started, DiagnosticsJSON: string(encoded),
		}
		if itemDiagnostic.CompletedAt != nil {
			record.CompletedAt = itemDiagnostic.CompletedAt
		}
		if err := s.store.SaveChannelCopyAttemptDiagnostic(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

func publishInvocationEvidence(outcome, stage string) *bool {
	switch {
	case outcome == "not_attempted":
		return boolPtr(false)
	case outcome == "sent", stage == "destination_message_id_extract":
		return boolPtr(true)
	case stage == "source_message_fetch", stage == "source_media_download",
		stage == "source_media_buffer", stage == "source_media_download_or_buffer",
		stage == "channel_store_read":
		return boolPtr(false)
	default:
		return nil
	}
}

func technicalCause(err error) error {
	var withCause interface{ Cause() error }
	if errors.As(err, &withCause) && withCause.Cause() != nil {
		return withCause.Cause()
	}
	return err
}

func safeTechnicalError(err error) (string, string) {
	cause := technicalCause(err)
	switch {
	case errors.Is(cause, context.DeadlineExceeded):
		return "deadline_exceeded", "The operation exceeded a context deadline."
	case errors.Is(cause, context.Canceled):
		return "context_canceled", "The operation was canceled."
	case errors.Is(cause, rpc.ErrTimeout):
		return "worker_timeout", "The worker request timed out; delivery may be uncertain."
	case errors.Is(cause, rpc.ErrUnavailable):
		return "worker_unavailable", "The worker did not return a usable response."
	case errors.Is(cause, rpc.ErrMediaTooLarge):
		return "media_too_large", "The source media exceeded the configured transfer limit."
	}
	var coded *rpc.Error
	if errors.As(cause, &coded) {
		code := coded.Code
		if len(code) == 0 || len(code) > 64 {
			return "worker_error", "The worker returned a classified error."
		}
		for _, r := range code {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '_' {
				return "worker_error", "The worker returned a classified error."
			}
		}
		return code, "The worker returned a classified error."
	}
	if cause != nil && cause.Error() == "destination_message_id_missing" {
		return "destination_message_id_missing", "The publishing response did not contain a destination message ID."
	}
	return "publishing_failed", "The publishing operation failed; inspect correlated worker diagnostics."
}

func diagnosticFailureStage(code string, err error) string {
	var stage interface{ FailureStage() string }
	if errors.As(err, &stage) && stage.FailureStage() != "" {
		return stage.FailureStage()
	}
	switch code {
	case publishing.CodePublishSourceMissing, publishing.CodePublishSourceMessageMissing:
		return "source_message_fetch"
	case publishing.CodePublishSourceMedia, publishing.CodePublishMediaTooLarge:
		return "source_media_download_or_buffer"
	case publishing.CodePublishUnknown:
		if errors.Is(technicalCause(err), rpc.ErrTimeout) ||
			errors.Is(technicalCause(err), rpc.ErrUnavailable) ||
			errors.Is(technicalCause(err), context.DeadlineExceeded) {
			return "destination_rpc_request"
		}
		return "telegram_publish_or_response"
	default:
		return "destination_rpc_request"
	}
}

func diagnosticOrigin(stage string) string {
	switch stage {
	case "source_message_fetch", "source_media_download", "source_media_buffer":
		return "source_worker_rpc"
	case "channel_store_read":
		return "channel_store"
	case "destination_rpc_request":
		return "destination_worker_rpc"
	case "telegram_publish_or_response":
		return "telegram_adapter"
	case "destination_message_id_extract":
		return "publishing_result"
	default:
		return "publishing_service"
	}
}

func boolPtr(value bool) *bool       { return &value }
func intPtr(value int) *int          { return &value }
func int64Ptr(value int64) *int64    { return &value }
func stringPtr(value string) *string { return &value }

func (s *Service) retryOperation(ctx context.Context, job automation.Job, op channelstore.ChannelCopyOperation,
	cause error, code string, items ...[]channelstore.ChannelCopyItem) error {
	var retryAfter time.Duration
	var withDelay interface{ RetryAfter() time.Duration }
	if errors.As(cause, &withDelay) {
		retryAfter = withDelay.RetryAfter()
	}
	if retryAfter <= 0 {
		var coded *rpc.Error
		if errors.As(cause, &coded) && coded.RetryAfter > 0 {
			retryAfter = time.Duration(coded.RetryAfter) * time.Second
		}
	}
	delay := retryAfter
	if delay <= 0 {
		delay = s.retryDelay
		for i := 1; i < job.Attempt && delay < s.maxBackoff; i++ {
			delay *= 2
		}
	}
	if delay > s.maxBackoff {
		delay = s.maxBackoff
	}
	next := s.now().Add(delay)
	if len(items) > 0 {
		if err := s.setGroupOutcome(ctx, op, items[0], nil, channelstore.ChannelCopyItemRetrying, code); err != nil {
			return &automation.JobError{Code: "copy_store_error", Message: "The copy retry state could not be saved.", Retryable: true}
		}
	}
	_ = s.store.SetChannelCopyOperationState(ctx, op.ID, channelstore.ChannelCopyRetrying,
		code, "The copy will retry after a temporary failure.", &next)
	return &automation.JobError{
		Code: code, Message: "The copy encountered a temporary failure.",
		Retryable: true, RetryAfter: retryAfter,
	}
}

func (s *Service) discoverRetry(ctx context.Context, job automation.Job, op channelstore.ChannelCopyOperation, err error) error {
	return s.retryOperation(ctx, job, op, err, copyErrorCode(err))
}

func workerError(err error) error {
	if err == nil {
		return nil
	}
	var coded *rpc.Error
	if errors.As(err, &coded) {
		return coded
	}
	return err
}

func copyErrorCode(err error) string {
	var coded *rpc.Error
	if errors.As(err, &coded) && coded.Code != "" {
		return coded.Code
	}
	if errors.Is(err, rpc.ErrUnavailable) || errors.Is(err, rpc.ErrNotConnected) ||
		errors.Is(err, rpc.ErrTimeout) {
		return "worker_unavailable"
	}
	return "copy_temporary_failure"
}

func retryablePublish(code string) bool {
	switch code {
	case publishing.CodeRateLimited, publishing.CodeWorkerUnavail, publishing.CodePublishSourceMedia,
		rpc.CodeNotConnected, rpc.CodeNeedsAuth:
		return true
	default:
		return false
	}
}

func isTerminal(status channelstore.ChannelCopyStatus) bool {
	switch status {
	case channelstore.ChannelCopyCompleted, channelstore.ChannelCopyPartialFailure,
		channelstore.ChannelCopyFailed, channelstore.ChannelCopyUnknown, channelstore.ChannelCopyCanceled:
		return true
	default:
		return false
	}
}

func parseRunEvent(eventID string) (string, int, bool) {
	index := strings.LastIndex(eventID, "#run-")
	if index <= 0 {
		return "", 0, false
	}
	run, err := strconv.Atoi(eventID[index+5:])
	if err != nil || run <= 0 {
		return "", 0, false
	}
	return eventID[:index], run, true
}

func stableRandomID(operationID string, sourceMessageID int) int64 {
	sum := sha256.Sum256([]byte(operationID + ":" + strconv.Itoa(sourceMessageID)))
	id := int64(binary.LittleEndian.Uint64(sum[:8]))
	if id == 0 {
		return 1
	}
	return id
}

func copyMessageType(message rpc.Message) string {
	if message.Media != nil && message.Media.Type != "" {
		return message.Media.Type
	}
	if strings.TrimSpace(message.Text) != "" {
		return "text"
	}
	return "unknown"
}

func storeError(err error) error {
	if err == nil {
		return nil
	}
	return &Error{500, "store_error", "The copy operation could not be recorded."}
}
