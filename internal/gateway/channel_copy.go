package gateway

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/mirza/telesync/internal/channelcopy"
	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

type channelCopyCreateRequest struct {
	Destination struct {
		AccountID string `json:"account_id"`
		ChannelID string `json:"channel_id"`
	} `json:"destination"`
	Range channelcopy.Range `json:"range"`
}

type channelCopyAccepted struct {
	OperationID          string `json:"operation_id"`
	Status               string `json:"status"`
	StatusURL            string `json:"status_url"`
	SnapshotMaxMessageID int    `json:"snapshot_max_message_id"`
}

func isChannelCopyRoute(segments []string) bool {
	return len(segments) >= 5 && segments[1] == "channels" &&
		segments[3] == "messages" && segments[4] == "copy"
}

func (s *Server) channelCopyRoute(ctx context.Context, w http.ResponseWriter, r *http.Request,
	sourceAccountID string, segments []string, requestID string) {

	sourceChannelID, err := parseChannelID(segments[2])
	if err != nil {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput, err.Error(), requestID)
		return
	}
	switch len(segments) {
	case 5:
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
				"Creating a channel copy requires POST.", requestID)
			return
		}
		s.createChannelCopy(ctx, w, r, sourceAccountID, sourceChannelID, requestID)
	case 6:
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
				"Reading a channel copy requires GET.", requestID)
			return
		}
		if !s.requireChannelCopyService(w, requestID) {
			return
		}
		view, _, ok := s.authorizeChannelCopyOperation(ctx, w, r, sourceAccountID,
			sourceChannelID, segments[5], false, requestID)
		if ok {
			writeJSON(w, http.StatusOK, envelope{Data: view, Meta: metaFor(requestID, s.cfg.Now())})
		}
	case 7:
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
				"Changing a channel-copy operation requires POST.", requestID)
			return
		}
		if !s.requireChannelCopyService(w, requestID) {
			return
		}
		_, op, ok := s.authorizeChannelCopyOperation(ctx, w, r, sourceAccountID,
			sourceChannelID, segments[5], true, requestID)
		if !ok {
			return
		}
		owner := actorOf(r).user.ID
		var (
			controlled channelstore.ChannelCopyOperation
			found      bool
		)
		switch segments[6] {
		case "pause":
			controlled, found, err = s.cfg.ChannelCopies.Pause(ctx, owner, op.PublicID)
		case "resume":
			controlled, found, err = s.cfg.ChannelCopies.Resume(ctx, owner, op.PublicID)
		case "cancel":
			controlled, found, err = s.cfg.ChannelCopies.Cancel(ctx, owner, op.PublicID)
		default:
			s.notFound(w, requestID)
			return
		}
		if err != nil {
			s.channelCopyFailure(w, err, requestID)
			return
		}
		if !found {
			s.notFound(w, requestID)
			return
		}
		view, _, found, err := s.cfg.ChannelCopies.Status(ctx, owner, controlled.PublicID)
		if err != nil {
			s.channelCopyFailure(w, err, requestID)
			return
		}
		if !found {
			s.notFound(w, requestID)
			return
		}
		writeJSON(w, http.StatusOK, envelope{Data: view, Meta: metaFor(requestID, s.cfg.Now())})
	default:
		s.notFound(w, requestID)
	}
}

func (s *Server) createChannelCopy(ctx context.Context, w http.ResponseWriter, r *http.Request,
	sourceAccountID string, sourceChannelID int64, requestID string) {

	a := actorOf(r)
	if a.user.ID <= 0 {
		s.forbidden(w, requestID)
		return
	}
	if !a.auth.Global(channelstore.PermissionContentPublish) {
		s.fail(w, http.StatusForbidden, CodePublishForbidden,
			"Copying channel history needs the content.publish permission.", requestID)
		return
	}
	if !s.requireChannelCopyService(w, requestID) {
		return
	}
	var req channelCopyCreateRequest
	if err := decodeJSONBodyLimited(w, r, &req, maxPublishBody); err != nil {
		s.fail(w, statusOfBodyError(err), CodeInvalidInput, err.Error(), requestID)
		return
	}
	if err := req.Range.Validate(); err != nil {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput, err.Error(), requestID)
		return
	}
	destinationAccountID := strings.TrimSpace(req.Destination.AccountID)
	destinationChannelID, err := parseChannelID(strings.TrimSpace(req.Destination.ChannelID))
	if destinationAccountID == "" || err != nil {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput,
			"destination.account_id and a positive destination.channel_id are required.", requestID)
		return
	}
	channels := s.accountChannels()
	if channels == nil || s.cfg.Accounts == nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Account-scoped channel storage is not configured.", requestID)
		return
	}
	sourceRow, found, err := channels.GetForAccount(ctx, sourceAccountID, sourceChannelID)
	if err != nil {
		s.storeError(w, "channel_copy_source", err, requestID)
		return
	}
	if !found {
		s.notFound(w, requestID)
		return
	}
	if !visible(a.auth, channelstore.KindChannel, channelstore.ActionView, sourceRow.ID) {
		s.forbidden(w, requestID)
		return
	}
	destinationAccount, err := s.cfg.Accounts.ByID(ctx, a.user.ID, destinationAccountID)
	if err != nil {
		if errors.Is(err, channelstore.ErrAccountNotFound) {
			s.notFound(w, requestID)
			return
		}
		s.storeError(w, "channel_copy_destination_account", err, requestID)
		return
	}
	if !accountAvailableForRouting(destinationAccount) {
		s.fail(w, http.StatusServiceUnavailable, CodeAccountNotConnected,
			"The selected destination account is not available.", requestID)
		return
	}
	destinationRow, found, err := channels.GetForAccount(ctx, destinationAccountID, destinationChannelID)
	if err != nil {
		s.storeError(w, "channel_copy_destination", err, requestID)
		return
	}
	if !found {
		s.notFound(w, requestID)
		return
	}
	if !visible(a.auth, channelstore.KindChannel, channelstore.ActionView, destinationRow.ID) {
		s.forbidden(w, requestID)
		return
	}

	workers := s.accountScopedWorkers(ctx, a.user.ID)
	sourceWorker, sourceAvailable := workers.Worker(sourceAccountID)
	if !sourceAvailable {
		s.fail(w, http.StatusServiceUnavailable, CodeAccountNotConnected,
			"No worker serves the selected source account.", requestID)
		return
	}
	destinationWorker, destinationAvailable := workers.Worker(destinationAccountID)
	if !destinationAvailable {
		s.fail(w, http.StatusServiceUnavailable, CodeAccountNotConnected,
			"No worker serves the selected destination account.", requestID)
		return
	}
	channel, err := destinationWorker.Channel(ctx, rpc.ChannelRef{ChannelID: destinationChannelID})
	if err != nil {
		s.channelCopyWorkerFailure(w, err, requestID)
		return
	}
	if !channel.Channel.Permissions.New {
		s.fail(w, http.StatusForbidden, CodePublishDenied,
			"The selected destination account may not post to this channel.", requestID)
		return
	}

	op, _, err := s.cfg.ChannelCopies.Accept(ctx, channelcopy.AcceptInput{
		UserID: a.user.ID, SourceAccountID: sourceAccountID,
		SourceLocalChannelID: sourceRow.ID, SourceChannelID: sourceRow.ChannelID,
		DestinationAccountID:      destinationAccountID,
		DestinationLocalChannelID: destinationRow.ID, DestinationChannelID: destinationRow.ChannelID,
		Range: req.Range, IdempotencyKey: r.Header.Get("Idempotency-Key"),
		SourceWorker: sourceWorker,
	})
	if err != nil {
		s.channelCopyFailure(w, err, requestID)
		return
	}
	statusURL := s.channelCopyStatusURL(sourceAccountID, sourceChannelID, op.PublicID)
	writeJSON(w, http.StatusAccepted, envelope{
		Data: channelCopyAccepted{
			OperationID: op.PublicID, Status: string(op.Status), StatusURL: statusURL,
			SnapshotMaxMessageID: op.SnapshotMaxMessageID,
		},
		Meta: metaFor(requestID, s.cfg.Now()),
	})
}

func (s *Server) requireChannelCopyService(w http.ResponseWriter, requestID string) bool {
	if s.cfg.ChannelCopies != nil {
		return true
	}
	s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
		"The durable channel-copy service is not configured.", requestID)
	return false
}

func (s *Server) authorizeChannelCopyOperation(ctx context.Context, w http.ResponseWriter, r *http.Request,
	sourceAccountID string, sourceChannelID int64, operationID string, write bool, requestID string) (channelcopy.OperationView, channelstore.ChannelCopyOperation, bool) {

	a := actorOf(r)
	if a.user.ID <= 0 {
		s.forbidden(w, requestID)
		return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
	}
	if write && !a.auth.Global(channelstore.PermissionContentPublish) {
		s.fail(w, http.StatusForbidden, CodePublishForbidden,
			"Changing a channel copy needs the content.publish permission.", requestID)
		return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
	}
	view, op, found, err := s.cfg.ChannelCopies.Status(ctx, a.user.ID, operationID)
	if err != nil {
		s.channelCopyFailure(w, err, requestID)
		return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
	}
	if !found || op.SourceAccountID != sourceAccountID || op.SourceChannelID != sourceChannelID {
		s.notFound(w, requestID)
		return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
	}
	channels := s.accountChannels()
	if channels == nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Account-scoped channel storage is not configured.", requestID)
		return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
	}
	for _, target := range []struct {
		accountID string
		channelID int64
		localID   int64
	}{
		{op.SourceAccountID, op.SourceChannelID, op.SourceLocalChannelID},
		{op.DestinationAccountID, op.DestinationChannelID, op.DestinationLocalChannelID},
	} {
		row, exists, err := channels.GetForAccount(ctx, target.accountID, target.channelID)
		if err != nil {
			s.storeError(w, "channel_copy_authorization", err, requestID)
			return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
		}
		if !exists || row.ID != target.localID {
			s.notFound(w, requestID)
			return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
		}
		if !visible(a.auth, channelstore.KindChannel, channelstore.ActionView, row.ID) {
			s.forbidden(w, requestID)
			return channelcopy.OperationView{}, channelstore.ChannelCopyOperation{}, false
		}
	}
	return view, op, true
}

func (s *Server) channelCopyStatusURL(accountID string, sourceChannelID int64, operationID string) string {
	return s.fullPath(accountsPrefix) + "/" + accountID + "/channels/" +
		strconv.FormatInt(sourceChannelID, 10) + "/messages/copy/" + operationID
}

func (s *Server) channelCopyFailure(w http.ResponseWriter, err error, requestID string) {
	var copyErr *channelcopy.Error
	if errors.As(err, &copyErr) {
		s.fail(w, copyErr.Status, copyErr.Code, copyErr.Message, requestID)
		return
	}
	s.fail(w, http.StatusInternalServerError, CodeStoreError,
		"The channel-copy operation could not be completed.", requestID)
}

func (s *Server) channelCopyWorkerFailure(w http.ResponseWriter, err error, requestID string) {
	switch {
	case errors.Is(err, rpc.ErrNeedsAuth):
		s.fail(w, http.StatusConflict, CodeNeedsAuth,
			"The destination Telegram account requires authorization.", requestID)
	case errors.Is(err, rpc.ErrNotConnected), errors.Is(err, rpc.ErrUnavailable), errors.Is(err, rpc.ErrTimeout):
		s.fail(w, http.StatusServiceUnavailable, CodeAccountNotConnected,
			"The destination Telegram connection is unavailable.", requestID)
	default:
		s.fail(w, http.StatusNotFound, CodePublishDestMissing,
			"The destination channel is unavailable to the selected account.", requestID)
	}
}
