package publishing

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

// Failure codes. They are the publishing route's documented codes, restated
// here because the producer must not import the HTTP gateway that renders them.
// The gateway's own constants carry the same strings; its tests pin what a
// client sees.
const (
	CodeInvalidInput                = "invalid_input"
	CodeStoreError                  = "store_error"
	CodeRateLimited                 = "rate_limited"
	CodeWorkerUnavail               = "worker_unavailable"
	CodePublishForbidden            = "publish_forbidden"
	CodePublishSourceMissing        = "publish_source_unavailable"
	CodePublishSourceMessageMissing = "publish_source_message_not_found"
	CodePublishSourceDenied         = "publish_source_forbidden"
	CodePublishDestMissing          = "publish_destination_unavailable"
	CodePublishDestDenied           = "publish_destination_forbidden"
	CodePublishDenied               = "publish_permission_denied"
	CodePublishUnsupported          = "publish_unsupported"
	CodePublishStickerUnsupported   = "publish_sticker_unsupported"
	CodePublishMediaTooLarge        = "publish_media_too_large"
	CodePublishConflict             = "publish_idempotency_conflict"
	CodePublishUnknown              = "publish_outcome_unknown"
	CodePublishFailed               = "publish_failed"
	// CodePublishPartial is an answer whose content went out but whose outcome
	// the record store refused. The caller must not read that as a clean
	// success: nothing is on record, so a retry with the same key will be
	// refused and a caller who assumes otherwise could publish it twice.
	CodePublishPartial               = "publish_partial_failure"
	CodePublishSourceMedia           = "publish_source_media_unavailable"
	CodePublishMediaUpload           = "publish_media_upload_failed"
	CodePublishWordPressAuth         = "publish_wordpress_auth_failed"
	CodePublishWordPressForbidden    = "publish_wordpress_forbidden"
	CodePublishWordPressTimeout      = "publish_wordpress_timeout"
	CodePublishWordPressUnreachable  = "publish_wordpress_unreachable"
	CodePublishWordPressIncompatible = "publish_wordpress_incompatible"
)

// Error is a failed publication together with the answer its caller owes.
//
// Status is the HTTP status the publishing route reports. A background run
// ignores it and reads Code and Message, so nothing outside the HTTP layer has
// to pretend to know about status codes.
//
// The field order is load-bearing: internal/gateway builds these with unkeyed
// literals through a type alias.
type Error struct {
	Status  int
	Code    string
	Message string
}

// ErrUnknownReplay marks a stored unknown returned without a new send.
var ErrUnknownReplay = errors.New("publishing: stored unknown replay")

type retryAfterError struct {
	cause error
	delay time.Duration
}

// classifiedError keeps the caller-safe publishing response separate from the
// original technical failure. The cause is available to internal diagnostics
// through the Go error chain and is never used as the user-facing message.
type classifiedError struct {
	failure *Error
	cause   error
	stage   string
}

func (e *classifiedError) Error() string {
	if e == nil || e.failure == nil {
		return ""
	}
	return e.failure.Error()
}

func (e *classifiedError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.failure == nil {
		if e.cause == nil {
			return nil
		}
		return []error{e.cause}
	}
	if e.cause == nil {
		return []error{e.failure}
	}
	return []error{e.failure, e.cause}
}

func (e *classifiedError) Cause() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func (e *classifiedError) FailureStage() string {
	if e == nil {
		return ""
	}
	return e.stage
}

func (e *classifiedError) PublishingError() *Error {
	if e == nil {
		return nil
	}
	return e.failure
}

func preserveCause(failure *Error, cause error) error {
	return preserveCauseAt(failure, cause, "")
}

func preserveCauseAt(failure *Error, cause error, stage string) error {
	if cause == nil {
		return failure
	}
	return &classifiedError{failure: failure, cause: cause, stage: stage}
}

func (e *retryAfterError) Error() string {
	if e == nil || e.cause == nil {
		return ""
	}
	return e.cause.Error()
}

func (e *retryAfterError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func (e *retryAfterError) RetryAfter() time.Duration {
	if e == nil {
		return 0
	}
	return e.delay
}

func withRetryAfter(failure error, cause error) error {
	var delay time.Duration
	var flood interface{ FloodSeconds() int }
	if errors.As(cause, &flood) && flood.FloodSeconds() > 0 {
		delay = time.Duration(flood.FloodSeconds()) * time.Second
	}
	if delay <= 0 {
		var coded *rpc.Error
		if errors.As(cause, &coded) && coded.RetryAfter > 0 {
			delay = time.Duration(coded.RetryAfter) * time.Second
		}
	}
	if delay <= 0 {
		return failure
	}
	return &retryAfterError{cause: failure, delay: delay}
}

// Error implements error.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// CodeOf reports the failure code of an error, whatever shape it arrived in.
// An error this pipeline did not classify is a store failure, which is what an
// unclassified failure has always been reported as.
func CodeOf(err error) string {
	var perr *Error
	if errors.As(err, &perr) && perr.Code != "" {
		return perr.Code
	}
	return CodeStoreError
}

// sendFailureOf is the rpc code a failed send names, whatever shape it arrived
// in. A worker reached over a socket answers with a sentinel joined to its
// error; one in this process may answer with the coded error alone. Both mean
// the same thing to a caller, so both read as the code.
func sendFailureOf(err error) string {
	switch {
	case errors.Is(err, rpc.ErrNeedsAuth):
		return rpc.CodeNeedsAuth
	case errors.Is(err, rpc.ErrNotConnected):
		return rpc.CodeNotConnected
	case errors.Is(err, rpc.ErrSendForbidden):
		return rpc.CodeSendForbidden
	case errors.Is(err, rpc.ErrSendUnsupported):
		return rpc.CodeSendUnsupported
	case errors.Is(err, rpc.ErrUploadInactivity):
		return rpc.CodeUploadInactivity
	case errors.Is(err, rpc.ErrSendOutcomeUnknown):
		return rpc.CodeSendOutcomeUnknown
	case errors.Is(err, rpc.ErrMediaTooLarge):
		return rpc.CodeMediaTooLarge
	case errors.Is(err, rpc.ErrMessageTooLong):
		return rpc.CodeMessageTooLong
	}
	var coded *rpc.Error
	if errors.As(err, &coded) {
		return coded.Code
	}
	return ""
}

// statusForRPCCode is the HTTP status one worker code is reported as.
func statusForRPCCode(code string) int {
	switch code {
	case rpc.CodeInvalidInput, rpc.CodeMessageTooLong, rpc.CodeSendUnsupported:
		return http.StatusBadRequest
	case rpc.CodeSendOutcomeUnknown:
		return http.StatusConflict
	case rpc.CodeSendForbidden:
		return http.StatusForbidden
	case rpc.CodeMediaTooLarge:
		return http.StatusRequestEntityTooLarge
	case rpc.CodeChannelNotFound, rpc.CodeNotFound:
		return http.StatusNotFound
	case rpc.CodeRateLimited:
		return http.StatusTooManyRequests
	case rpc.CodeNeedsAuth, rpc.CodeMembershipLimit:
		return http.StatusConflict
	case rpc.CodeNotConnected, CodeWorkerUnavail:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

// statusOf picks the HTTP status for a worker failure.
func statusOf(err error, code string) int {
	switch code {
	case CodePublishDenied, CodePublishForbidden:
		return http.StatusForbidden
	case CodePublishUnsupported, CodePublishStickerUnsupported:
		return http.StatusUnprocessableEntity
	case CodePublishSourceMissing, CodePublishSourceMessageMissing, CodePublishDestMissing:
		return http.StatusNotFound
	case CodePublishSourceMedia, CodePublishMediaUpload:
		// The stage is named in the code; the answer is that the other side of
		// the transfer did not do its part.
		return http.StatusBadGateway
	case CodePublishMediaTooLarge:
		return http.StatusRequestEntityTooLarge
	case CodeRateLimited:
		return http.StatusTooManyRequests
	case CodePublishUnknown:
		return http.StatusConflict
	case rpc.CodeNeedsAuth:
		return http.StatusConflict
	case CodeWorkerUnavail:
		return http.StatusServiceUnavailable
	}
	var coded *rpc.Error
	if errors.As(err, &coded) {
		return statusForRPCCode(coded.Code)
	}
	return http.StatusInternalServerError
}

// messageFor is the caller-facing sentence for a worker failure.
//
// The stage the failure happened in is what a caller acts on, so a post that
// carried an attachment and was refused is described as the destination
// refusing the attachment — never as the source attachment being unreadable,
// which is a different failure with a different remedy.
func messageFor(err error, code string) string {
	switch sendFailureOf(err) {
	case rpc.CodeNeedsAuth:
		return "The Telegram account requires authorization before it can publish."
	case rpc.CodeNotConnected:
		return "The Telegram connection is not ready to publish."
	case rpc.CodeSendForbidden:
		return "The destination refused the message: this account may not post there."
	case rpc.CodeSendUnsupported:
		return "This content cannot be sent to that destination."
	case rpc.CodeMessageTooLong:
		return "The message text is too long to send."
	case rpc.CodeMediaTooLarge:
		return "The attachment is too large to send."
	}
	if code == CodePublishMediaUpload {
		return "The destination did not accept the attachment; nothing was published."
	}
	if code == CodePublishStickerUnsupported {
		return "The destination cannot publish this sticker as a native Telegram sticker."
	}
	return "The message could not be published."
}

// classifySend turns a failed send into both answers it has to give: the state
// the durable record is left in, and the error the caller is answered with.
//
// A failure Telegram (or a WordPress site) answered is a failure; one we never
// heard back from is unknown, and is never retried behind the caller's back.
func classifySend(sendErr error, mediaSent bool) (channelstore.PublishStatus, *classifiedError) {
	status := channelstore.PublishFailed
	code := CodePublishFailed
	var flood interface{ FloodSeconds() int }
	// A worker answers with a sentinel or with a coded error, and both must
	// classify the same way: the caller's answer depends on the stage that
	// failed, not on whether the worker was reached over a socket.
	sent := sendFailureOf(sendErr)
	switch {
	case errors.As(sendErr, &flood):
		code = CodeRateLimited
	case sent == rpc.CodeNeedsAuth:
		code = rpc.CodeNeedsAuth
	case sent == rpc.CodeRateLimited:
		code = CodeRateLimited
	case sent == rpc.CodeNotConnected:
		code = CodeWorkerUnavail
	case sent == rpc.CodeSendForbidden:
		code = CodePublishDenied
	case sent == rpc.CodeSendUnsupported:
		// The destination cannot take this content at all. It is not a source
		// problem: the attachment was read and is in hand.
		code = CodePublishUnsupported
	case sent == rpc.CodeUploadInactivity:
		code = CodePublishMediaUpload
	case sent == rpc.CodeSendOutcomeUnknown:
		status, code = channelstore.PublishUnknown, CodePublishUnknown
	case sent == rpc.CodeMediaTooLarge:
		code = CodePublishMediaTooLarge
	case errors.Is(sendErr, context.Canceled), errors.Is(sendErr, context.DeadlineExceeded):
		// The caller's own request ended while the send was in flight, so the
		// post may already be on the channel and nothing here can say whether
		// it is. That is an uncertain outcome, not a recorded failure: a
		// failure would hand the key back for a retry and could publish the
		// same thing twice. A worker that answers with a named code has already
		// said more than this, and is classified above.
		status, code = channelstore.PublishUnknown, CodePublishUnknown
	case errors.Is(sendErr, rpc.ErrTimeout), errors.Is(sendErr, rpc.ErrUnavailable):
		status, code = channelstore.PublishUnknown, CodePublishUnknown
	case mediaSent && sent == "":
		// The attachment was read successfully and the destination would not
		// take the post carrying it. That is a destination failure and is named
		// as one, never as an unreadable source. Only an error that names no
		// stage at all lands here: one that does name a stage is answered above
		// with the stage it names.
		code = CodePublishMediaUpload
	}
	failure := &Error{
		Status:  statusOf(sendErr, code),
		Code:    code,
		Message: messageFor(sendErr, code),
	}
	return status, &classifiedError{failure: failure, cause: sendErr}
}
