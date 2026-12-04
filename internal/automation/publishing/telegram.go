package publishing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

// TelegramResult is what one Telegram destination confirmed about the sent
// message.
type TelegramResult struct {
	// Message is the message Telegram returned for the send. It is nil when the
	// backend accepted the message but returned nothing that describes it.
	Message *rpc.Message
	// Messages and GroupedID are populated for confirmed native albums.
	Messages  []rpc.Message
	GroupedID string
	// DestinationChannelID is the destination channel id as the route reports
	// it, a decimal string so JavaScript cannot truncate it.
	DestinationChannelID string
	// UnsendableEntities counts formatting spans that could not be rebuilt for
	// the outgoing message. The text is sent regardless; the loss is reported
	// rather than hidden.
	UnsendableEntities int
	// Replayed is true when this answer is an earlier confirmed result being
	// returned again, and nothing was sent now.
	Replayed bool
	// Recorded says whether this attempt's outcome reached the idempotency
	// record — on a replay, the record that is being replayed. It is false only
	// when the record write was refused.
	Recorded bool
	// RecordErrorCode is empty while Recorded is true, and otherwise names why
	// the outcome is not on record.
	RecordErrorCode string
	// Reclaimed is true when this key was taken over from an attempt that never
	// reported an outcome. The content may already be on the channel, so this
	// is not an ordinary retry and must not be presented as one.
	Reclaimed bool
	// Payload is the response's "data" object as JSON. It is what an idempotent
	// replay answers with, so the same request always gets the same answer —
	// unless the outcome could not be recorded, in which case it carries
	// "recorded": false and was never stored.
	Payload json.RawMessage
}

// PublishTelegram sends one prepared post to one Telegram destination and
// records the attempt.
//
// The actor is the account the post is published as. It is resolved again at
// execution time for a background run, so publishing is never done on a grant
// that has been withdrawn.
//
// An idempotency key makes a retry safe: a confirmed success is replayed and
// never repeated, and an attempt whose outcome is unknown is not retried behind
// the caller's back. A request without a key is simply sent.
func (s *Service) PublishTelegram(ctx context.Context, a Actor, clientKey string, req Request) (TelegramResult, error) {
	if err := s.requirePublishPermission(a); err != nil {
		return TelegramResult{}, err
	}
	if err := Validate(req); err != nil {
		return TelegramResult{}, &Error{http.StatusBadRequest, CodeInvalidInput, err.Error()}
	}

	source, err := s.resolvePublishSource(ctx, a, req)
	if err != nil {
		return TelegramResult{}, err
	}
	destID, err := strconv.ParseInt(req.Destination.ChannelID, 10, 64)
	if err != nil || destID <= 0 {
		return TelegramResult{}, &Error{http.StatusBadRequest, CodeInvalidInput,
			"destination.channel_id must be a positive Telegram channel id."}
	}
	accountID := strings.TrimSpace(req.Destination.AccountID)
	if accountID == "" {
		// Interactive callers carry the selected account in their authenticated
		// actor. Workflow callers carry the destination's separately persisted
		// account, which may differ from the source account.
		accountID = strings.TrimSpace(a.AccountID)
	}
	destination, err := s.resolvePublishDestination(ctx, a, clientKey, accountID, destID)
	if err != nil {
		return TelegramResult{}, err
	}

	operation, err := s.beginPublish(ctx, a, req.IdempotencyKey,
		accountID, accountID+":"+clientKey+":"+req.Destination.ChannelID, requestHash(req))
	if err != nil {
		return TelegramResult{}, err
	}
	if operation != nil && operation.Status == channelstore.PublishSucceeded {
		// A confirmed success is replayed, never repeated.
		return TelegramResult{
			DestinationChannelID: req.Destination.ChannelID,
			Replayed:             true,
			Recorded:             true,
			Reclaimed:            operation.Reclaimed,
			Payload:              publishAnswer(storedPayload(operation.Result), operation, true),
		}, nil
	}

	if len(source.members) > 0 {
		album, buildErr := s.buildAlbumSend(ctx, source, req)
		if buildErr != nil {
			s.finishPublish(ctx, operation, channelstore.PublishFailed, "", CodeOf(buildErr))
			return TelegramResult{}, buildErr
		}
		albumWorker, ok := destination.(AlbumWorker)
		if !ok {
			unsupported := &Error{http.StatusBadRequest, CodePublishUnsupported,
				"The destination connection does not support native media albums."}
			s.finishPublish(ctx, operation, channelstore.PublishFailed, "", unsupported.Code)
			return TelegramResult{}, unsupported
		}
		result, sendErr := albumWorker.SendAlbum(ctx, album)
		if sendErr != nil {
			status, failure := classifySend(sendErr, true)
			s.finishPublish(ctx, operation, status, "", failure.PublishingError().Code)
			return TelegramResult{}, withRetryAfter(failure, sendErr)
		}
		if len(result.Messages) != len(album.Items) || result.GroupedID == "" {
			failure := &Error{http.StatusConflict, CodePublishUnknown,
				"The destination accepted the album request but did not confirm every grouped message; it will not be resent automatically."}
			s.finishPublish(ctx, operation, channelstore.PublishUnknown, "", failure.Code)
			return TelegramResult{}, failure
		}
		body := map[string]any{
			"messages":    result.Messages,
			"grouped_id":  result.GroupedID,
			"destination": map[string]any{"client_key": clientKey, "channel_id": req.Destination.ChannelID},
		}
		if result.UnsendableEntities > 0 {
			body["unsendable_entities"] = result.UnsendableEntities
		}
		payload, marshalErr := json.Marshal(body)
		if marshalErr != nil {
			s.finishPublish(ctx, operation, channelstore.PublishUnknown, "", CodeStoreError)
			return TelegramResult{}, &Error{http.StatusInternalServerError, CodeStoreError, "The album result could not be encoded."}
		}
		recorded, recordCode := recordState(
			s.finishPublish(ctx, operation, channelstore.PublishSucceeded, string(payload), ""))
		return TelegramResult{
			Messages: result.Messages, GroupedID: result.GroupedID,
			DestinationChannelID: req.Destination.ChannelID,
			UnsendableEntities:   result.UnsendableEntities,
			Recorded:             recorded, RecordErrorCode: recordCode,
			Reclaimed: operation != nil && operation.Reclaimed,
			Payload:   publishAnswer(payload, operation, recorded),
		}, nil
	}
	send, err := s.buildSend(ctx, source, req)
	if err != nil {
		// Nothing has been sent: the draft failed while it was being prepared,
		// which is the one stage that is always safe to try again.
		s.finishPublish(ctx, operation, channelstore.PublishFailed, "", CodeOf(err))
		return TelegramResult{}, err
	}
	// The post goes out on the destination's connection, and only there: the
	// source connection is how the attachment was read and sends nothing.
	result, sendErr := destination.SendMessage(ctx, send)
	if sendErr != nil {
		status, failure := classifySend(sendErr, send.Media != nil)
		publicFailure := failure.PublishingError()
		if send.Media != nil && send.Media.Kind == "sticker" && publicFailure.Code == CodePublishUnsupported {
			publicFailure.Code = CodePublishStickerUnsupported
			publicFailure.Status = http.StatusUnprocessableEntity
			publicFailure.Message = messageFor(sendErr, publicFailure.Code)
		}
		s.finishPublish(ctx, operation, status, "", publicFailure.Code)
		return TelegramResult{}, withRetryAfter(failure, sendErr)
	}

	body := map[string]any{
		"message":     result.Message,
		"destination": map[string]any{"client_key": clientKey, "channel_id": req.Destination.ChannelID},
	}
	if result.UnsendableEntities > 0 {
		body["unsendable_entities"] = result.UnsendableEntities
	}
	payload, err := json.Marshal(body)
	if err != nil {
		s.finishPublish(ctx, operation, channelstore.PublishSucceeded, "", "")
		return TelegramResult{}, &Error{http.StatusInternalServerError, CodeStoreError,
			"The result could not be encoded."}
	}
	recorded, recordCode := recordState(
		s.finishPublish(ctx, operation, channelstore.PublishSucceeded, string(payload), ""))
	return TelegramResult{
		Message:              result.Message,
		DestinationChannelID: req.Destination.ChannelID,
		UnsendableEntities:   result.UnsendableEntities,
		Recorded:             recorded, RecordErrorCode: recordCode,
		Reclaimed: operation != nil && operation.Reclaimed,
		Payload:   publishAnswer(payload, operation, recorded),
	}, nil
}

// beginPublish records the attempt, or reports the state of an earlier one.
//
// destinationID identifies the target for the record: "client_key:channel_id"
// for a Telegram destination, "wp:site_id" for a WordPress one. A nil operation
// with a nil error means "no idempotency key, run it now".
func (s *Service) beginPublish(ctx context.Context, a Actor, key, accountID, destinationID, hash string) (*channelstore.PublishOperation, error) {
	if key == "" {
		return nil, nil
	}
	if s.Publishes == nil {
		return nil, &Error{http.StatusServiceUnavailable, CodeStoreError,
			"The publishing record store is unavailable."}
	}
	destType := "telegram"
	if strings.HasPrefix(destinationID, "wp:") {
		destType = "wordpress"
	}
	op, created, err := s.Publishes.BeginPublishOperation(ctx, channelstore.PublishOperation{
		UserID:          a.UserID,
		AccountID:       accountID,
		IdempotencyKey:  key,
		RequestHash:     hash,
		DestinationType: destType,
		DestinationID:   destinationID,
	})
	if errors.Is(err, channelstore.ErrIdempotencyConflict) {
		return nil, &Error{http.StatusConflict, CodePublishConflict,
			"This idempotency key was already used for a different request."}
	}
	if err != nil {
		return nil, &Error{http.StatusInternalServerError, CodeStoreError, err.Error()}
	}
	if created {
		if op.Reclaimed {
			// The key was taken over from an attempt that never reported an
			// outcome. That attempt may already have reached the destination,
			// so this is not an ordinary retry: the same content can be posted
			// twice, and an operator reading the log should know which key did
			// it. It is the row's history, so every later run under this key
			// says the same thing.
			s.logf("publishing: attempt %d for %s runs under a key taken over from an abandoned attempt; the content may already be there",
				op.ID, op.DestinationID)
		}
		return &op, nil
	}
	switch op.Status {
	case channelstore.PublishSucceeded:
		return &op, nil
	case channelstore.PublishUnknown:
		return nil, fmt.Errorf("%w: %w", ErrUnknownReplay, &Error{http.StatusConflict, CodePublishUnknown,
			"The earlier attempt with this key has no confirmed outcome and is not retried."})
	default:
		return nil, &Error{http.StatusConflict, CodePublishConflict,
			"The earlier attempt with this key is still in flight."}
	}
}

// finishPublish records what the attempt achieved. A missing operation is not
// an error: the request had no idempotency key.
//
// The record is written on a context of its own rather than the caller's. It is
// what makes the next request safe, and a caller that has already gone away —
// a dropped connection, a request that ran out of time — must not leave the key
// with no outcome: a key with no outcome can never be used again, so the post
// would be neither delivered nor repeatable. The deadline bounds the write so a
// store that is closing cannot hold a finished request open.
//
// A write that still fails is named in the log and returned to the caller of
// the attempt. The attempt is then stranded and that is a fact an operator and
// a caller both need, not a detail to lose.
func (s *Service) finishPublish(ctx context.Context, op *channelstore.PublishOperation,
	status channelstore.PublishStatus, result, errorCode string) error {

	if op == nil || s.Publishes == nil {
		return nil
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishPublishTimeout)
	defer cancel()
	err := s.Publishes.FinishPublishOperation(writeCtx, *op, status, result, errorCode)
	switch {
	case err == nil:
	case errors.Is(err, channelstore.ErrPublishReservationLost):
		// The attempt was taken over while it was running. This outcome belongs
		// to a publication nobody is tracking, and the owner's answer is the
		// one the row keeps.
		s.logf("publishing: attempt %d was taken over before its outcome %s was recorded; the outcome is dropped",
			op.ID, status)
	default:
		s.logf("publishing: the outcome of attempt %d (%s) could not be recorded and its key is stranded: %v",
			op.ID, status, err)
	}
	return err
}

// recordState reports an attempt's record outcome in the two shapes a caller
// reads: whether the outcome is on record, and the code that explains a false.
func recordState(err error) (recorded bool, code string) {
	if err != nil {
		return false, CodePublishPartial
	}
	return true, ""
}

// withJSONField adds one key to a JSON object without decoding and re-encoding
// it.
//
// The payload is the destination's own answer as bytes and carries 64-bit ids —
// the document id in a custom-emoji entity is the ordinary case, and Telegram's
// ids run past 2^53. Decoding into map[string]any turns every number into a
// float64, which silently rounds them, so a round trip through a map would
// publish an id that never existed. Splicing leaves every other byte exactly as
// the destination sent it.
func withJSONField(payload []byte, field string, value any) []byte {
	body := bytes.TrimSpace(payload)
	if len(body) < 2 || body[0] != '{' || body[len(body)-1] != '}' {
		return payload
	}
	name, err := json.Marshal(field)
	if err != nil {
		return payload
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return payload
	}
	added := make([]byte, 0, len(body)+len(name)+len(raw)+3)
	added = append(added, '{')
	added = append(added, name...)
	added = append(added, ':')
	added = append(added, raw...)
	if inner := bytes.TrimSpace(body[1 : len(body)-1]); len(inner) > 0 {
		added = append(added, ',')
		added = append(added, inner...)
	}
	return append(added, '}')
}

// unrecordedOutcome marks a payload whose outcome the store refused.
//
// The content went out, so the answer keeps the result the caller needs — the
// message that now exists — and says plainly that nothing is on record. A
// caller who read a clean success would expect a retry with this key to work,
// and might publish the same content again under another one.
//
// Only the answer carries this. The stored result never does: a payload
// carrying it is by construction one the store did not take, so a replay can
// never be handed a flag that claims the opposite of the truth.
func unrecordedOutcome(payload []byte) []byte {
	return withJSONField(withJSONField(payload, "recorded", false), "record_error_code", CodePublishPartial)
}

// publishAnswer is the response's data object: the stored result, plus what
// this call has to say about it.
//
// `reclaimed` is read from the row rather than from the bytes, so it is still
// there when the take-over's own attempt fails and stores nothing — the moment
// a caller most needs to be told the content may already be on the channel.
// The stored result carries no such key: the row records where it came from.
func publishAnswer(stored []byte, op *channelstore.PublishOperation, recorded bool) []byte {
	answer := stored
	if !recorded {
		answer = unrecordedOutcome(answer)
	}
	if op != nil && op.Reclaimed {
		answer = withJSONField(answer, "reclaimed", true)
	}
	return answer
}

// finishPublishTimeout bounds one outcome write. It is longer than the store's
// own busy timeout so a contended database answers rather than being abandoned,
// and short enough that a store being closed does not hold a request open.
const finishPublishTimeout = 10 * time.Second

// storedPayload is the "data" object an earlier attempt recorded.
//
// v0.0.2 stored the whole HTTP envelope in the operation row. It is unwrapped
// here so a replay of a row written before this release answers with the same
// object a new one would, instead of nesting it one level deeper.
func storedPayload(raw string) json.RawMessage {
	if strings.TrimSpace(raw) == "" {
		return json.RawMessage("{}")
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &probe); err == nil {
		if data, ok := probe["data"]; ok {
			return data
		}
	}
	return json.RawMessage(raw)
}
