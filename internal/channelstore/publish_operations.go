package channelstore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// PublishStatus is where one publishing attempt stands.
type PublishStatus string

const (
	// PublishInFlight means the attempt started and has not reported a result.
	// A second request with the same key must wait for it rather than post
	// twice.
	PublishInFlight PublishStatus = "in_flight"
	// PublishSucceeded means the destination confirmed the publish. A retry
	// returns the stored result.
	PublishSucceeded PublishStatus = "succeeded"
	// PublishFailed means the destination refused. A retry is allowed.
	PublishFailed PublishStatus = "failed"
	// PublishUnknown means the request reached the destination but no answer
	// came back. It is never re-run automatically: the post may already exist.
	PublishUnknown PublishStatus = "unknown"
)

// PublishOperation is one publishing attempt, kept so a request carrying the
// same Idempotency-Key cannot publish twice.
//
// It is not a publication history: it holds only what a retry needs.
type PublishOperation struct {
	ID     int64
	UserID int64
	// AccountID is the user-owned account this publication runs under. It is
	// what the background job is bound to, so a publish recorded for one user's
	// account is never delivered through another's session. It is empty only on
	// a row that predates account ownership.
	AccountID       string
	IdempotencyKey  string
	RequestHash     string
	DestinationType string // "telegram" or "wordpress"
	DestinationID   string
	Status          PublishStatus
	Result          string
	ErrorCode       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	// ReservedAt is the stamp that owns this attempt: set when the attempt is
	// reserved or taken over, and what FinishPublishOperation matches against.
	// Two callers can hold the same row id — an abandoned attempt and whoever
	// takes it over — and this is what keeps the loser from overwriting the
	// winner's outcome.
	ReservedAt time.Time
	// Reclaimed is true for an attempt that was taken over from one which never
	// reported an outcome. That earlier attempt may have reached the
	// destination before its outcome was lost, so a caller must not present
	// this as an ordinary retry: it may publish the same content a second time.
	//
	// It is a property of the row, not of one call: once a key has been taken
	// over, every later attempt under it carries the same warning, because the
	// content may be on the channel from that moment on.
	Reclaimed bool
}

// ErrIdempotencyConflict means the idempotency key was already used for a
// different request body.
var ErrIdempotencyConflict = errors.New("channelstore: idempotency key already used for a different request")

// ErrPublishOperationNotFound means no stored operation matched.
var ErrPublishOperationNotFound = errors.New("channelstore: publish operation not found")

// ErrPublishReservationLost means this caller no longer owns the attempt it is
// reporting on: the attempt was taken over while it was still running. Its
// outcome is not the row's outcome any more, and writing it would replace the
// owner's answer with one that belongs to a publication nobody is tracking.
var ErrPublishReservationLost = errors.New("channelstore: publish attempt was taken over before its outcome was recorded")

// ErrInvalidPublishOperation means the attempt record itself is not usable.
var ErrInvalidPublishOperation = errors.New("channelstore: invalid publish operation")

// AbandonedAttemptAfter is how long an attempt may sit in flight before a later
// request may take it over.
//
// An attempt that never reported an outcome — a process that died, a store that
// refused the write — leaves its key with no answer at all, and such a key is
// unusable for ever. This is the point at which that is accepted and the key is
// handed back.
//
// It is deliberately far longer than any attempt can run: the gateway bounds
// one upstream call at 30 seconds, so a row still in flight a day later is not a
// slow publication, it is a dead one. The length is what keeps a take-over from
// racing a live attempt. It does not, and cannot, make the take-over safe in the
// other direction: the earlier attempt may have reached the destination before
// its outcome was lost, and a take-over then publishes the same content twice.
// That risk is the price of unblocking the key, and is why the result is marked
// as reclaimed rather than presented as an ordinary retry.
const AbandonedAttemptAfter = 24 * time.Hour

// publishAccountScope is the account identity one publish key is scoped to.
//
// The same value is used for the row that is written and the row that is read,
// because two different spellings of one scope would let a retry look for its
// own attempt in the wrong place and publish a second time. Account ids are
// minted opaque (`acc_` plus Crockford base32) and contain no whitespace, so
// trimming never merges two accounts; it only keeps a padded value from landing
// in a scope the lookup cannot find again.
func publishAccountScope(accountID string) string {
	return strings.TrimSpace(accountID)
}

// publishOperationColumns is every column scanPublishOperation reads, in order.
const publishOperationColumns = `id, user_id, account_id, idempotency_key, request_hash, destination_type, destination_id,
	status, result, error_code, created_at, updated_at, reserved_at, reclaimed_attempt`

// scanPublishOperation reads one attempt row.
func scanPublishOperation(row scanner) (PublishOperation, bool, error) {
	var (
		out            PublishOperation
		status         string
		createdAt      string
		updatedAt      string
		reservedAt     string
		reclaimed      int64
		destinationTyp string
		accountID      sql.NullString
	)
	err := row.Scan(&out.ID, &out.UserID, &accountID, &out.IdempotencyKey, &out.RequestHash, &destinationTyp,
		&out.DestinationID, &status, &out.Result, &out.ErrorCode, &createdAt, &updatedAt, &reservedAt, &reclaimed)
	if errors.Is(err, sql.ErrNoRows) {
		return PublishOperation{}, false, nil
	}
	if err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: get publish operation: %w", err)
	}
	out.AccountID = accountID.String
	out.DestinationType = destinationTyp
	out.Status = PublishStatus(status)
	out.CreatedAt = parseTime(createdAt)
	out.UpdatedAt = parseTime(updatedAt)
	out.ReservedAt = parseTime(reservedAt)
	out.Reclaimed = reclaimed != 0
	return out, true, nil
}

// findPublishOperation reads one attempt inside one account scope, on a
// connection the caller already holds.
//
// The scope predicate is the unique key's own expression, so a lookup can never
// face two rows that the schema considers the same key and pick one. The
// residual `account_id IS ?` keeps a NULL account (a WordPress publish, or an
// operation from before accounts existed) distinct from an empty one: that
// namespace is the legacy one and nothing may read across it.
func findPublishOperation(ctx context.Context, q queryer, userID int64, accountID, key string) (PublishOperation, bool, error) {
	scope := publishAccountScope(accountID)
	return scanPublishOperation(q.QueryRowContext(ctx,
		`SELECT `+publishOperationColumns+` FROM publish_operations
		WHERE user_id = ? AND COALESCE(account_id, '') = ? AND account_id IS ? AND idempotency_key = ?`,
		userID, scope, nullableText(scope), key))
}

// publishOperationGuard states why a reservation may proceed only from a row
// the caller's own scope can read. Anything else is a broken record or a row
// belonging to another namespace, and neither may grant a right to publish.
const publishOperationGuard = "channelstore: the recorded publish operation is not readable in its own account scope"

// BeginPublishOperation records the start of one publishing attempt.
//
// The reservation is made by writing, not by reading first and writing after:
// two callers that read the same earlier state would both believe they own the
// attempt. The insert carries the unique key and asks SQLite to skip a row that
// already holds it, so exactly one caller in one account scope is ever told to
// run, whatever order the others arrive in.
//
// created is true when the caller may run the attempt: it is a new key, a retry
// of one that failed, or a take-over of one that has been in flight so long it
// is abandoned. It is false when an attempt with the same key is still running,
// already succeeded, or left an unknown outcome — the caller then reports the
// stored state instead of publishing again.
//
// A take-over is returned with Reclaimed set. The attempt it took over never
// reported an outcome, so it may have reached the destination: that reservation
// is not an ordinary retry and may publish the same content a second time.
//
// Nothing is handed back until the transaction has committed. A caller that is
// told to run holds a reservation the database has kept, so a failed commit
// never turns into an attempt the store cannot see.
func (s *Store) BeginPublishOperation(ctx context.Context, op PublishOperation) (PublishOperation, bool, error) {
	if op.IdempotencyKey == "" {
		return PublishOperation{}, false, ErrInvalidPublishOperation
	}
	scope := publishAccountScope(op.AccountID)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: begin publish operation: %w", err)
	}
	// Everything below reads and writes through tx: the store keeps one
	// connection, so a second one asked for mid-transaction would wait for the
	// first and never come back.
	defer tx.Rollback()

	now := s.now()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO publish_operations (
	user_id, account_id, idempotency_key, request_hash, destination_type, destination_id,
	status, result, error_code, created_at, updated_at, reserved_at, reclaimed_attempt)
	VALUES (?, ?, ?, ?, ?, ?, ?, '', '', ?, ?, ?, 0)
	ON CONFLICT(user_id, COALESCE(account_id, ''), idempotency_key) DO NOTHING`,
		op.UserID, nullableText(scope), op.IdempotencyKey, op.RequestHash, op.DestinationType, op.DestinationID,
		string(PublishInFlight), formatTime(now), formatTime(now), formatTime(now))
	if err != nil {
		// An integrity failure that is not this key's reservation is a broken
		// request, not a competing one, and is reported as itself.
		return PublishOperation{}, false, fmt.Errorf("channelstore: begin publish operation: %w", err)
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: begin publish operation: %w", err)
	}
	if inserted == 1 {
		stored, found, err := findPublishOperation(ctx, tx, op.UserID, scope, op.IdempotencyKey)
		if err != nil {
			return PublishOperation{}, false, err
		}
		if !found {
			return PublishOperation{}, false, errors.New(publishOperationGuard)
		}
		if err := tx.Commit(); err != nil {
			return PublishOperation{}, false, fmt.Errorf("channelstore: begin publish operation: %w", err)
		}
		return stored, true, nil
	}

	// The insert was skipped, so this key is already reserved in this scope and
	// the row that holds it is read back through the same transaction.
	existing, found, err := findPublishOperation(ctx, tx, op.UserID, scope, op.IdempotencyKey)
	if err != nil {
		return PublishOperation{}, false, err
	}
	if !found {
		// The unique key treats a NULL account and an empty one as one scope;
		// this lookup deliberately does not. A row stored the other way is not
		// this request's row: it is neither replayed nor overwritten, and no
		// execution right is handed out on the strength of it.
		return PublishOperation{}, false, fmt.Errorf(
			"channelstore: begin publish operation: key %q is held outside account scope %q", op.IdempotencyKey, scope)
	}
	// A conflict is decided by the stored hash, not by an error string: a
	// database that is busy or full has not seen a different request body.
	if existing.RequestHash != op.RequestHash {
		return existing, false, ErrIdempotencyConflict
	}
	// A failure may be retried on its own. An attempt that is still in flight
	// may not — unless it has been in flight for so long that it is not a slow
	// publication but a dead one, and its key would otherwise be unusable for
	// ever. A confirmed success and an uncertain one keep their answer for
	// ever: both say something about the destination that no later request may
	// contradict.
	takeover := false
	switch existing.Status {
	case PublishFailed:
	case PublishInFlight:
		if s.now().Sub(existing.UpdatedAt) < AbandonedAttemptAfter {
			return existing, false, nil
		}
		takeover = true
	default:
		return existing, false, nil
	}

	// The row is reopened rather than a second one created, and the guard names
	// the row's own identity, body and owner. `reserved_at` is the owner: a
	// take-over writes it, so a second caller cannot match a row that has just
	// changed hands — and, unlike `updated_at`, it is not rewritten by
	// FinishPublishOperation, so the winner's own outcome is never mistaken for
	// somebody else's.
	reservedAt := formatTime(s.now())
	reopened, err := tx.ExecContext(ctx,
		`UPDATE publish_operations SET status = ?, error_code = '', updated_at = ?, reserved_at = ?,
		        reclaimed_attempt = reclaimed_attempt OR ?
		WHERE id = ? AND status = ? AND reserved_at = ?
		  AND user_id = ? AND COALESCE(account_id, '') = ? AND account_id IS ?
		  AND idempotency_key = ? AND request_hash = ?`,
		string(PublishInFlight), reservedAt, reservedAt, boolInt(takeover), existing.ID, string(existing.Status),
		formatTime(existing.ReservedAt),
		op.UserID, scope, nullableText(scope), op.IdempotencyKey, op.RequestHash)
	if err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: reopen publish operation %d: %w", existing.ID, err)
	}
	changed, err := reopened.RowsAffected()
	if err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: reopen publish operation %d: %w", existing.ID, err)
	}
	stored, found, err := findPublishOperation(ctx, tx, op.UserID, scope, op.IdempotencyKey)
	if err != nil {
		return PublishOperation{}, false, err
	}
	if !found {
		return PublishOperation{}, false, errors.New(publishOperationGuard)
	}
	if changed != 1 {
		// Somebody else reopened it first, or it stopped being in the state
		// this caller found. The stored state is what this caller gets, not a
		// second execution right.
		return stored, false, nil
	}
	if err := tx.Commit(); err != nil {
		return PublishOperation{}, false, fmt.Errorf("channelstore: reopen publish operation %d: %w", existing.ID, err)
	}
	return stored, true, nil
}

// FinishPublishOperation records the outcome of an attempt.
//
// The write is guarded by the reservation that produced it. An attempt taken
// over while it was still running keeps its row id, so two callers can hold the
// same one; without this guard the loser's late outcome would silently replace
// the winner's and the record would end up contradicting the destination. A
// caller whose reservation is gone is told so and writes nothing.
func (s *Store) FinishPublishOperation(ctx context.Context, op PublishOperation, status PublishStatus, result, errorCode string) error {
	switch status {
	case PublishSucceeded, PublishFailed, PublishUnknown:
	default:
		return ErrInvalidPublishOperation
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE publish_operations SET status = ?, result = ?, error_code = ?, updated_at = ?
		WHERE id = ? AND reserved_at = ?`,
		string(status), result, errorCode, formatTime(s.now()), op.ID, formatTime(op.ReservedAt))
	if err != nil {
		return fmt.Errorf("channelstore: finish publish operation %d: %w", op.ID, err)
	}
	if changed, _ := res.RowsAffected(); changed == 0 {
		return s.publishOperationGone(ctx, op.ID)
	}
	return nil
}

// publishOperationGone names why an outcome could not be written: the attempt
// is not there at all, or it is there and somebody else holds it now.
func (s *Store) publishOperationGone(ctx context.Context, id int64) error {
	var found int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM publish_operations WHERE id = ?`, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPublishOperationNotFound
	}
	if err != nil {
		return fmt.Errorf("channelstore: finish publish operation %d: %w", id, err)
	}
	return ErrPublishReservationLost
}

// PublishIdempotencyKey derives the key that makes one publication one
// publication.
//
// The owner and its account are part of the key, and that is the point. Two
// users may legitimately copy the same remote message to the same destination,
// and a key built from the message alone would make the second user's publish a
// silent no-op — their content would never arrive and nothing would say why. A
// key that names the owner makes each user's publish its own.
//
// The same owner asking twice for the same source and destination gets the same
// key back, which is what makes a retry one publication rather than two.
//
// The key is a digest: it is bounded, and no source metadata lands in the
// publisher's idempotency record.
func (s *Store) PublishIdempotencyKey(_ context.Context, ownerUserID int64, accountID, kind, networkKey string, channelID, messageID int64, destinationID string) (string, error) {
	if ownerUserID <= 0 || strings.TrimSpace(accountID) == "" {
		// Work with no owning account is work nothing may execute, and it must
		// not share a key with a real owner's publication.
		return "", fmt.Errorf("%w: an idempotency key needs an owning account", ErrInvalidPublishOperation)
	}
	identity := strings.Join([]string{
		kind,
		strconv.FormatInt(ownerUserID, 10),
		strings.TrimSpace(accountID),
		networkKey,
		strconv.FormatInt(channelID, 10),
		strconv.FormatInt(messageID, 10),
		destinationID,
	}, "\x00")
	sum := sha256.Sum256([]byte(identity))
	return "pub-v2-" + hex.EncodeToString(sum[:]), nil
}

// GetPublishOperation returns a legacy/unscoped attempt for one user and key.
// Personal-account publication must use GetPublishOperationForAccount.
func (s *Store) GetPublishOperation(ctx context.Context, userID int64, key string) (PublishOperation, bool, error) {
	return findPublishOperation(ctx, s.db, userID, "", key)
}

// GetPublishOperationForAccount returns one stored attempt within the named
// account scope. An empty account ID selects legacy/unscoped operations only.
func (s *Store) GetPublishOperationForAccount(ctx context.Context, userID int64, accountID, key string) (PublishOperation, bool, error) {
	return findPublishOperation(ctx, s.db, userID, accountID, key)
}
