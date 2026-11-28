package channelstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type ChannelCopyStatus string

const (
	ChannelCopyQueued         ChannelCopyStatus = "queued"
	ChannelCopyRunning        ChannelCopyStatus = "running"
	ChannelCopyRetrying       ChannelCopyStatus = "retrying"
	ChannelCopyPaused         ChannelCopyStatus = "paused"
	ChannelCopyCompleted      ChannelCopyStatus = "completed"
	ChannelCopyPartialFailure ChannelCopyStatus = "partial_failure"
	ChannelCopyFailed         ChannelCopyStatus = "failed"
	ChannelCopyUnknown        ChannelCopyStatus = "unknown"
	ChannelCopyCanceled       ChannelCopyStatus = "canceled"
)

type ChannelCopyItemStatus string

const (
	ChannelCopyItemPending  ChannelCopyItemStatus = "pending"
	ChannelCopyItemRetrying ChannelCopyItemStatus = "retrying"
	ChannelCopyItemSending  ChannelCopyItemStatus = "sending"
	ChannelCopyItemSent     ChannelCopyItemStatus = "sent"
	ChannelCopyItemFailed   ChannelCopyItemStatus = "failed"
	ChannelCopyItemUnknown  ChannelCopyItemStatus = "unknown"
)

var (
	ErrInvalidChannelCopyOperation       = errors.New("channelstore: invalid channel copy operation")
	ErrChannelCopyOperationNotFound      = errors.New("channelstore: channel copy operation not found")
	ErrChannelCopyIdempotencyConflict    = errors.New("channelstore: channel copy idempotency key already used for another request")
	ErrInvalidChannelCopyItem            = errors.New("channelstore: invalid channel copy item")
	ErrChannelCopyOperationStateConflict = errors.New("channelstore: channel copy operation state conflict")
)

// ChannelCopyOperation is the durable parent record for one range copy.
type ChannelCopyOperation struct {
	ID                        int64
	PublicID                  string
	UserID                    int64
	SourceAccountID           string
	SourceLocalChannelID      int64
	SourceChannelID           int64
	DestinationAccountID      string
	DestinationLocalChannelID int64
	DestinationChannelID      int64
	RangeJSON                 string
	SnapshotMaxMessageID      int
	IdempotencyKey            string
	RequestFingerprint        string
	Status                    ChannelCopyStatus
	RunNumber                 int
	DiscoveryComplete         bool
	TotalItems                int
	CompletedItems            int
	FailedItems               int
	UnknownItems              int
	LastErrorCode             string
	LastErrorMessage          string
	NextAttemptAt             *time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	CompletedAt               *time.Time
}

// ChannelCopyItem is one persisted source message and, after confirmation, its
// mapped destination message.
type ChannelCopyItem struct {
	ID                   int64
	OperationID          int64
	SourceMessageID      int
	DestinationMessageID int
	GroupedID            string
	Status               ChannelCopyItemStatus
	RandomID             int64
	SourcePayload        string
	LastErrorCode        string
	LastErrorMessage     string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type ChannelCopyItemOutcome struct {
	SourceMessageID      int
	DestinationMessageID int
	Status               ChannelCopyItemStatus
	ErrorCode            string
	ErrorMessage         string
}

// ChannelCopyMapping joins a persisted source message to the destination message
// created by one completed copy item.
type ChannelCopyMapping struct {
	Operation ChannelCopyOperation
	Item      ChannelCopyItem
}

const channelCopyOperationColumns = `id, public_id, user_id, source_account_id,
	source_local_channel_id, source_channel_id, destination_account_id,
	destination_local_channel_id, destination_channel_id, range_json,
	snapshot_max_message_id, idempotency_key, request_fingerprint, status,
	run_number, discovery_complete, total_items, completed_items, failed_items,
	unknown_items, last_error_code, last_error_message, next_attempt_at,
	created_at, updated_at, completed_at`

const channelCopyItemColumns = `id, operation_id, source_message_id,
	destination_message_id, grouped_id, status, random_id, source_payload,
	last_error_code, last_error_message, created_at, updated_at`

type copyScanner interface {
	Scan(...any) error
}

func scanChannelCopyOperation(row copyScanner) (ChannelCopyOperation, error) {
	var (
		out                        ChannelCopyOperation
		status                     string
		discoveryComplete          int
		nextAttemptAt, completedAt sql.NullString
		createdAt, updatedAt       string
	)
	err := row.Scan(
		&out.ID, &out.PublicID, &out.UserID, &out.SourceAccountID,
		&out.SourceLocalChannelID, &out.SourceChannelID, &out.DestinationAccountID,
		&out.DestinationLocalChannelID, &out.DestinationChannelID, &out.RangeJSON,
		&out.SnapshotMaxMessageID, &out.IdempotencyKey, &out.RequestFingerprint, &status,
		&out.RunNumber, &discoveryComplete, &out.TotalItems, &out.CompletedItems, &out.FailedItems,
		&out.UnknownItems, &out.LastErrorCode, &out.LastErrorMessage, &nextAttemptAt,
		&createdAt, &updatedAt, &completedAt,
	)
	if err != nil {
		return ChannelCopyOperation{}, err
	}
	out.Status = ChannelCopyStatus(status)
	out.DiscoveryComplete = discoveryComplete != 0
	out.CreatedAt = parseTime(createdAt)
	out.UpdatedAt = parseTime(updatedAt)
	if nextAttemptAt.Valid {
		t := parseTime(nextAttemptAt.String)
		out.NextAttemptAt = &t
	}
	if completedAt.Valid {
		t := parseTime(completedAt.String)
		out.CompletedAt = &t
	}
	return out, nil
}

func scanChannelCopyItem(row copyScanner) (ChannelCopyItem, error) {
	var out ChannelCopyItem
	var status, createdAt, updatedAt string
	if err := row.Scan(&out.ID, &out.OperationID, &out.SourceMessageID,
		&out.DestinationMessageID, &out.GroupedID, &status, &out.RandomID,
		&out.SourcePayload, &out.LastErrorCode, &out.LastErrorMessage, &createdAt, &updatedAt); err != nil {
		return ChannelCopyItem{}, err
	}
	out.Status = ChannelCopyItemStatus(status)
	out.CreatedAt = parseTime(createdAt)
	out.UpdatedAt = parseTime(updatedAt)
	return out, nil
}

// BeginChannelCopyOperation stores a new operation or returns the prior
// operation for an identical idempotency key. The bound account/local-channel
// identities are validated in the database before an operation is accepted.
func (s *Store) BeginChannelCopyOperation(ctx context.Context, op ChannelCopyOperation) (ChannelCopyOperation, bool, error) {
	if op.UserID <= 0 || strings.TrimSpace(op.SourceAccountID) == "" ||
		strings.TrimSpace(op.DestinationAccountID) == "" || op.SourceLocalChannelID <= 0 ||
		op.DestinationLocalChannelID <= 0 || op.SourceChannelID <= 0 || op.DestinationChannelID <= 0 ||
		strings.TrimSpace(op.RangeJSON) == "" || strings.TrimSpace(op.RequestFingerprint) == "" ||
		op.SnapshotMaxMessageID < 0 {
		return ChannelCopyOperation{}, false, ErrInvalidChannelCopyOperation
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: begin channel copy: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if strings.TrimSpace(op.IdempotencyKey) != "" {
		existing, found, err := channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
			FROM channel_copy_operations WHERE user_id = ? AND source_account_id = ? AND idempotency_key = ?`,
			op.UserID, op.SourceAccountID, strings.TrimSpace(op.IdempotencyKey))
		if err != nil {
			return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: lookup channel copy idempotency: %w", err)
		}
		if found {
			if existing.RequestFingerprint != op.RequestFingerprint {
				return ChannelCopyOperation{}, false, ErrChannelCopyIdempotencyConflict
			}
			return existing, false, nil
		}
	}

	var identitiesMatch int
	err = tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM telegram_accounts sa
JOIN managed_channels sc ON sc.id = ? AND sc.account_id = sa.id AND sc.channel_id = ?
JOIN telegram_accounts da ON da.id = ?
JOIN managed_channels dc ON dc.id = ? AND dc.account_id = da.id AND dc.channel_id = ?
WHERE sa.id = ? AND sa.owner_user_id = ?
  AND da.owner_user_id = ?`,
		op.SourceLocalChannelID, op.SourceChannelID,
		op.DestinationAccountID, op.DestinationLocalChannelID, op.DestinationChannelID,
		op.SourceAccountID, op.UserID, op.UserID,
	).Scan(&identitiesMatch)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: verify channel copy ownership: %w", err)
	}
	if identitiesMatch != 1 {
		return ChannelCopyOperation{}, false, ErrInvalidChannelCopyOperation
	}

	publicID, err := newSendPublicID()
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: create channel copy id: %w", err)
	}
	now := s.now()
	res, err := tx.ExecContext(ctx, `INSERT INTO channel_copy_operations (
		public_id, user_id, source_account_id, source_local_channel_id, source_channel_id,
		destination_account_id, destination_local_channel_id, destination_channel_id,
		range_json, snapshot_max_message_id, idempotency_key, request_fingerprint,
		status, run_number, discovery_complete, total_items, completed_items,
		failed_items, unknown_items, last_error_code, last_error_message,
		next_attempt_at, created_at, updated_at, completed_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'queued', 1, 0, 0, 0, 0, 0, '', '', NULL, ?, ?, NULL)`,
		publicID, op.UserID, op.SourceAccountID, op.SourceLocalChannelID, op.SourceChannelID,
		op.DestinationAccountID, op.DestinationLocalChannelID, op.DestinationChannelID,
		op.RangeJSON, op.SnapshotMaxMessageID, strings.TrimSpace(op.IdempotencyKey),
		op.RequestFingerprint, formatTime(now), formatTime(now))
	if err != nil {
		if isUniqueViolation(err) && strings.TrimSpace(op.IdempotencyKey) != "" {
			existing, found, lookupErr := s.ChannelCopyOperationByIdempotency(ctx, op.UserID, op.SourceAccountID, op.IdempotencyKey)
			if lookupErr != nil {
				return ChannelCopyOperation{}, false, lookupErr
			}
			if found {
				if existing.RequestFingerprint != op.RequestFingerprint {
					return ChannelCopyOperation{}, false, ErrChannelCopyIdempotencyConflict
				}
				return existing, false, nil
			}
		}
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: insert channel copy operation: %w", err)
	}
	rowID, err := res.LastInsertId()
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: read channel copy id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit channel copy: %w", err)
	}
	op.ID = rowID
	op.PublicID = publicID
	op.IdempotencyKey = strings.TrimSpace(op.IdempotencyKey)
	op.Status = ChannelCopyQueued
	op.RunNumber = 1
	op.CreatedAt = now
	op.UpdatedAt = now
	return op, true, nil
}

func channelCopyOperationQuery(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) (ChannelCopyOperation, bool, error) {
	op, err := scanChannelCopyOperation(q.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelCopyOperation{}, false, nil
	}
	return op, err == nil, err
}

func (s *Store) ChannelCopyOperationByIdempotency(ctx context.Context, userID int64, sourceAccountID, key string) (ChannelCopyOperation, bool, error) {
	return channelCopyOperationQuery(ctx, s.db, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND source_account_id = ? AND idempotency_key = ?`,
		userID, sourceAccountID, strings.TrimSpace(key))
}

// ChannelCopyOperationFor returns only an operation owned by userID.
func (s *Store) ChannelCopyOperationFor(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	return channelCopyOperationQuery(ctx, s.db, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND public_id = ?`, userID, strings.TrimSpace(publicID))
}

// ChannelCopyOperation returns an operation by its opaque public ID.
func (s *Store) ChannelCopyOperation(ctx context.Context, publicID string) (ChannelCopyOperation, bool, error) {
	return channelCopyOperationQuery(ctx, s.db, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE public_id = ?`, strings.TrimSpace(publicID))
}

// ChannelCopyMappingsForSource returns only confirmed destination mappings for
// one account/channel/message. A source may have been copied by several
// independent operations to different destinations.
func (s *Store) ChannelCopyMappingsForSource(ctx context.Context, sourceAccountID string, sourceChannelID int64, sourceMessageID int) ([]ChannelCopyMapping, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.public_id, i.source_message_id
		FROM channel_copy_operations o
		JOIN channel_copy_items i ON i.operation_id = o.id
		WHERE o.source_account_id = ? AND o.source_channel_id = ?
		  AND i.source_message_id = ? AND i.status = 'sent'
		  AND i.destination_message_id > 0
		ORDER BY o.id`, strings.TrimSpace(sourceAccountID), sourceChannelID, sourceMessageID)
	if err != nil {
		return nil, fmt.Errorf("channelstore: find destination mappings for source message: %w", err)
	}
	type sourceMapping struct {
		publicID string
		sourceID int
	}
	var candidates []sourceMapping
	for rows.Next() {
		var candidate sourceMapping
		if err := rows.Scan(&candidate.publicID, &candidate.sourceID); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("channelstore: scan destination mapping: %w", err)
		}
		candidates = append(candidates, candidate)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("channelstore: read destination mapping identities: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("channelstore: close destination mappings: %w", err)
	}
	var out []ChannelCopyMapping
	for _, candidate := range candidates {
		op, found, err := s.ChannelCopyOperation(ctx, candidate.publicID)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, ErrInvalidChannelCopyOperation
		}
		items, err := s.ChannelCopyItems(ctx, op.ID)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if item.SourceMessageID == candidate.sourceID && item.Status == ChannelCopyItemSent && item.DestinationMessageID > 0 {
				out = append(out, ChannelCopyMapping{Operation: op, Item: item})
				break
			}
		}
	}
	return out, nil
}

// AddChannelCopyItems persists selected source messages before any send begins.
// The unique operation/message key makes discovery idempotent across restarts.
func (s *Store) AddChannelCopyItems(ctx context.Context, operationID int64, items []ChannelCopyItem) error {
	if operationID <= 0 {
		return ErrInvalidChannelCopyItem
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: begin channel copy item batch: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := formatTime(s.now())
	for _, item := range items {
		if item.SourceMessageID <= 0 || item.RandomID == 0 ||
			strings.TrimSpace(item.SourcePayload) == "" ||
			(item.Status != "" && item.Status != ChannelCopyItemPending) {
			return ErrInvalidChannelCopyItem
		}
		_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO channel_copy_items (
			operation_id, source_message_id, destination_message_id, grouped_id, status,
			random_id, source_payload, last_error_code, last_error_message, created_at, updated_at
		) VALUES (?, ?, 0, ?, 'pending', ?, ?, '', '', ?, ?)`,
			operationID, item.SourceMessageID, item.GroupedID, item.RandomID,
			item.SourcePayload, now, now)
		if err != nil {
			return fmt.Errorf("channelstore: persist channel copy message %d: %w", item.SourceMessageID, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET total_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ?),
		    updated_at = ? WHERE id = ?`, operationID, now, operationID); err != nil {
		return fmt.Errorf("channelstore: update channel copy progress: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: commit channel copy item batch: %w", err)
	}
	return nil
}

func (s *Store) MarkChannelCopyDiscoveryComplete(ctx context.Context, operationID int64) error {
	now := formatTime(s.now())
	res, err := s.db.ExecContext(ctx, `UPDATE channel_copy_operations
		SET discovery_complete = 1,
		    total_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ?),
		    updated_at = ?
		WHERE id = ? AND status NOT IN ('canceled', 'unknown', 'completed', 'partial_failure', 'failed')`,
		operationID, now, operationID)
	if err != nil {
		return fmt.Errorf("channelstore: complete channel copy discovery: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChannelCopyOperationStateConflict
	}
	return nil
}

func (s *Store) ChannelCopyItems(ctx context.Context, operationID int64) ([]ChannelCopyItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+channelCopyItemColumns+`
		FROM channel_copy_items WHERE operation_id = ? ORDER BY source_message_id`, operationID)
	if err != nil {
		return nil, fmt.Errorf("channelstore: list channel copy items: %w", err)
	}
	defer rows.Close()
	var out []ChannelCopyItem
	for rows.Next() {
		item, err := scanChannelCopyItem(rows)
		if err != nil {
			return nil, fmt.Errorf("channelstore: scan channel copy item: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channelstore: read channel copy items: %w", err)
	}
	return out, nil
}

func (s *Store) SetChannelCopyItemOutcomes(ctx context.Context, operationID int64, outcomes []ChannelCopyItemOutcome) error {
	if operationID <= 0 {
		return ErrInvalidChannelCopyItem
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: begin channel copy outcomes: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := formatTime(s.now())
	for _, out := range outcomes {
		if out.SourceMessageID <= 0 {
			return ErrInvalidChannelCopyItem
		}
		switch out.Status {
		case ChannelCopyItemPending, ChannelCopyItemRetrying, ChannelCopyItemSending, ChannelCopyItemSent,
			ChannelCopyItemFailed, ChannelCopyItemUnknown:
		default:
			return ErrInvalidChannelCopyItem
		}
		if (out.Status == ChannelCopyItemSent) != (out.DestinationMessageID > 0) {
			return ErrInvalidChannelCopyItem
		}
		res, err := tx.ExecContext(ctx, `UPDATE channel_copy_items
			SET destination_message_id = ?, status = ?, last_error_code = ?,
			    last_error_message = ?, updated_at = ?
			WHERE operation_id = ? AND source_message_id = ?`,
			out.DestinationMessageID, string(out.Status), out.ErrorCode, out.ErrorMessage,
			now, operationID, out.SourceMessageID)
		if err != nil {
			return fmt.Errorf("channelstore: update channel copy message %d: %w", out.SourceMessageID, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrInvalidChannelCopyItem
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET completed_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ? AND status = 'sent'),
		    failed_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ? AND status = 'failed'),
		    unknown_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ? AND status = 'unknown'),
		    total_items = (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ?),
		    updated_at = ? WHERE id = ?`,
		operationID, operationID, operationID, operationID, now, operationID)
	if err != nil {
		return fmt.Errorf("channelstore: update channel copy counts: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: commit channel copy outcomes: %w", err)
	}
	return nil
}

func (s *Store) SetChannelCopyOperationState(ctx context.Context, operationID int64, status ChannelCopyStatus,
	errorCode, errorMessage string, nextAttempt *time.Time) error {
	if operationID <= 0 || !validChannelCopyStatus(status) {
		return ErrInvalidChannelCopyOperation
	}
	now := s.now()
	var completed any
	if status == ChannelCopyCompleted || status == ChannelCopyPartialFailure ||
		status == ChannelCopyFailed || status == ChannelCopyUnknown || status == ChannelCopyCanceled {
		completed = formatTime(now)
	}
	var next any
	if nextAttempt != nil {
		next = formatTime(*nextAttempt)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = ?, last_error_code = ?, last_error_message = ?, next_attempt_at = ?,
		    updated_at = ?, completed_at = COALESCE(?, completed_at)
		WHERE id = ?`, string(status), errorCode, errorMessage, next,
		formatTime(now), completed, operationID)
	if err != nil {
		return fmt.Errorf("channelstore: update channel copy state: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChannelCopyOperationNotFound
	}
	return nil
}

func validChannelCopyStatus(status ChannelCopyStatus) bool {
	switch status {
	case ChannelCopyQueued, ChannelCopyRunning, ChannelCopyRetrying, ChannelCopyPaused,
		ChannelCopyCompleted, ChannelCopyPartialFailure, ChannelCopyFailed,
		ChannelCopyUnknown, ChannelCopyCanceled:
		return true
	default:
		return false
	}
}

func (s *Store) StartChannelCopyOperation(ctx context.Context, operationID int64) (bool, error) {
	now := formatTime(s.now())
	res, err := s.db.ExecContext(ctx, `UPDATE channel_copy_operations SET status = 'running',
		attempt_count = attempt_count + 1, next_attempt_at = NULL, updated_at = ?
		WHERE id = ? AND status IN ('queued', 'retrying', 'running')`, now, operationID)
	if err != nil {
		return false, fmt.Errorf("channelstore: start channel copy: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) PauseChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	return s.controlChannelCopyOperation(ctx, userID, publicID, `UPDATE channel_copy_operations
		SET status = 'paused', updated_at = ?
		WHERE user_id = ? AND public_id = ? AND status IN ('queued', 'running', 'retrying')`,
		ChannelCopyPaused)
}

func (s *Store) ResumeChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	return s.controlChannelCopyOperation(ctx, userID, publicID, `UPDATE channel_copy_operations
		SET status = 'queued', run_number = run_number + 1, last_error_code = '',
		    last_error_message = '', next_attempt_at = NULL, completed_at = NULL, updated_at = ?
		WHERE user_id = ? AND public_id = ? AND status = 'paused'`,
		ChannelCopyQueued)
}

func (s *Store) CancelChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	return s.controlChannelCopyOperation(ctx, userID, publicID, `UPDATE channel_copy_operations
		SET status = 'canceled', completed_at = ?, updated_at = ?
		WHERE user_id = ? AND public_id = ? AND status IN ('queued', 'running', 'retrying', 'paused')`,
		ChannelCopyCanceled)
}

func (s *Store) controlChannelCopyOperation(ctx context.Context, userID int64, publicID, update string,
	target ChannelCopyStatus) (ChannelCopyOperation, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: begin channel copy control: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := formatTime(s.now())
	var args []any
	if target == ChannelCopyCanceled {
		args = []any{now, now, userID, strings.TrimSpace(publicID)}
	} else {
		args = []any{now, userID, strings.TrimSpace(publicID)}
	}
	res, err := tx.ExecContext(ctx, update, args...)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: control channel copy: %w", err)
	}
	changed, _ := res.RowsAffected()
	op, found, err := channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND public_id = ?`, userID, strings.TrimSpace(publicID))
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: read controlled channel copy: %w", err)
	}
	if !found {
		return ChannelCopyOperation{}, false, nil
	}
	if changed == 0 {
		if err := tx.Commit(); err != nil {
			return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit channel copy control: %w", err)
		}
		return op, true, nil
	}
	if err := tx.Commit(); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit channel copy control: %w", err)
	}
	_ = target
	return op, true, nil
}
