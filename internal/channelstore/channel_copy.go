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
	DiscoveryBeforeID         int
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
	ArchivedAt                *time.Time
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
	SourceDate           time.Time
	AttemptCount         int
	LastAttemptAt        *time.Time
	CopiedAt             *time.Time
	MessageType          string
}

type ChannelCopyItemOutcome struct {
	SourceMessageID      int
	DestinationMessageID int
	Status               ChannelCopyItemStatus
	ErrorCode            string
	ErrorMessage         string
}

// ChannelCopyAttemptDiagnostic is a bounded, sanitized snapshot for one
// publication attempt. DiagnosticsJSON is produced by the publishing caller;
// this store keeps it opaque and never stores message or media contents.
type ChannelCopyAttemptDiagnostic struct {
	OperationID     int64
	SourceMessageID int
	AttemptNumber   int
	TraceID         string
	StartedAt       time.Time
	CompletedAt     *time.Time
	DiagnosticsJSON string
}

// ChannelCopyMapping joins a persisted source message to the destination message
// created by one completed copy item.
type ChannelCopyMapping struct {
	Operation ChannelCopyOperation
	Item      ChannelCopyItem
}

type ChannelCopyListFilter struct {
	Status string
	Query  string
	Limit  int
	Offset int
}

type ChannelCopySummary struct {
	Total               int `json:"total"`
	Pending             int `json:"pending"`
	Active              int `json:"active"`
	Paused              int `json:"paused"`
	Completed           int `json:"completed"`
	CompletedWithErrors int `json:"completed_with_errors"`
	Failed              int `json:"failed"`
	Cancelled           int `json:"cancelled"`
}

const channelCopyOperationColumns = `id, public_id, user_id, source_account_id,
	source_local_channel_id, source_channel_id, destination_account_id,
	destination_local_channel_id, destination_channel_id, range_json,
	snapshot_max_message_id, idempotency_key, request_fingerprint, status,
	run_number, discovery_complete, total_items, completed_items, failed_items,
	unknown_items, last_error_code, last_error_message, next_attempt_at,
	created_at, updated_at, completed_at, discovery_before_id, archived_at`

const channelCopyItemColumns = `id, operation_id, source_message_id,
	destination_message_id, grouped_id, status, random_id, source_payload,
	last_error_code, last_error_message, created_at, updated_at, source_date,
	attempt_count, last_attempt_at, copied_at, message_type`

type copyScanner interface {
	Scan(...any) error
}

func scanChannelCopyOperation(row copyScanner) (ChannelCopyOperation, error) {
	var (
		out                                    ChannelCopyOperation
		status                                 string
		discoveryComplete                      int
		nextAttemptAt, completedAt, archivedAt sql.NullString
		createdAt, updatedAt                   string
	)
	err := row.Scan(
		&out.ID, &out.PublicID, &out.UserID, &out.SourceAccountID,
		&out.SourceLocalChannelID, &out.SourceChannelID, &out.DestinationAccountID,
		&out.DestinationLocalChannelID, &out.DestinationChannelID, &out.RangeJSON,
		&out.SnapshotMaxMessageID, &out.IdempotencyKey, &out.RequestFingerprint, &status,
		&out.RunNumber, &discoveryComplete, &out.TotalItems, &out.CompletedItems, &out.FailedItems,
		&out.UnknownItems, &out.LastErrorCode, &out.LastErrorMessage, &nextAttemptAt,
		&createdAt, &updatedAt, &completedAt, &out.DiscoveryBeforeID, &archivedAt,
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
	if archivedAt.Valid {
		t := parseTime(archivedAt.String)
		out.ArchivedAt = &t
	}
	return out, nil
}

func scanChannelCopyItem(row copyScanner) (ChannelCopyItem, error) {
	var out ChannelCopyItem
	var status, createdAt, updatedAt, sourceDate string
	var lastAttemptAt, copiedAt sql.NullString
	if err := row.Scan(&out.ID, &out.OperationID, &out.SourceMessageID,
		&out.DestinationMessageID, &out.GroupedID, &status, &out.RandomID,
		&out.SourcePayload, &out.LastErrorCode, &out.LastErrorMessage, &createdAt, &updatedAt,
		&sourceDate, &out.AttemptCount, &lastAttemptAt, &copiedAt, &out.MessageType); err != nil {
		return ChannelCopyItem{}, err
	}
	out.Status = ChannelCopyItemStatus(status)
	out.CreatedAt = parseTime(createdAt)
	out.UpdatedAt = parseTime(updatedAt)
	out.SourceDate = parseTime(sourceDate)
	if lastAttemptAt.Valid {
		t := parseTime(lastAttemptAt.String)
		out.LastAttemptAt = &t
	}
	if copiedAt.Valid {
		t := parseTime(copiedAt.String)
		out.CopiedAt = &t
	}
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

// ListChannelCopyOperations returns only the caller's operations, newest first.
func (s *Store) ListChannelCopyOperations(ctx context.Context, userID int64, filter ChannelCopyListFilter) ([]ChannelCopyOperation, int, error) {
	if userID <= 0 || filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 {
		return nil, 0, ErrInvalidChannelCopyOperation
	}
	where := ` WHERE o.user_id = ? AND o.archived_at IS NULL AND (? = '' OR o.status = ?)
		AND (? = '' OR o.public_id LIKE ? OR CAST(o.source_channel_id AS TEXT) LIKE ?
		OR CAST(o.destination_channel_id AS TEXT) LIKE ?
		OR EXISTS (SELECT 1 FROM managed_channels c
			WHERE c.id IN (o.source_local_channel_id, o.destination_local_channel_id)
			  AND lower(c.title) LIKE lower(?)))`
	q := strings.TrimSpace(filter.Query)
	search := "%" + q + "%"
	args := []any{userID, filter.Status, filter.Status, q, search, search, search, search}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_copy_operations o`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("channelstore: count channel copy operations: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+qualifiedChannelCopyColumns("o")+`
		FROM channel_copy_operations o`+where+`
		ORDER BY o.created_at DESC, o.id DESC LIMIT ? OFFSET ?`,
		append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("channelstore: list channel copy operations: %w", err)
	}
	defer rows.Close()
	var out []ChannelCopyOperation
	for rows.Next() {
		op, err := scanChannelCopyOperation(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("channelstore: scan channel copy operation: %w", err)
		}
		out = append(out, op)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("channelstore: read channel copy operations: %w", err)
	}
	return out, total, nil
}

func qualifiedChannelCopyColumns(alias string) string {
	parts := strings.Split(channelCopyOperationColumns, ",")
	for i := range parts {
		parts[i] = alias + "." + strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ", ")
}

func (s *Store) ChannelCopyOperationsSummary(ctx context.Context, userID int64) (ChannelCopySummary, error) {
	var out ChannelCopySummary
	if userID <= 0 {
		return out, ErrInvalidChannelCopyOperation
	}
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM channel_copy_operations
		WHERE user_id = ? AND archived_at IS NULL GROUP BY status`, userID)
	if err != nil {
		return out, fmt.Errorf("channelstore: summarize channel copy operations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return out, fmt.Errorf("channelstore: scan channel copy summary: %w", err)
		}
		out.Total += count
		switch status {
		case "queued":
			out.Pending += count
		case "running", "retrying":
			out.Active += count
		case "paused":
			out.Paused += count
		case "completed":
			out.Completed += count
		case "partial_failure":
			out.CompletedWithErrors += count
		case "failed":
			out.Failed += count
		case "canceled":
			out.Cancelled += count
		}
	}
	return out, rows.Err()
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
		sourceDate := ""
		if !item.SourceDate.IsZero() {
			sourceDate = formatTime(item.SourceDate.UTC())
		}
		_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO channel_copy_items (
			operation_id, source_message_id, destination_message_id, grouped_id, status,
			random_id, source_payload, last_error_code, last_error_message, created_at, updated_at,
			source_date, attempt_count, last_attempt_at, copied_at, message_type
		) VALUES (?, ?, 0, ?, 'pending', ?, ?, '', '', ?, ?, ?, 0, NULL, NULL, ?)`,
			operationID, item.SourceMessageID, item.GroupedID, item.RandomID,
			item.SourcePayload, now, now, sourceDate, item.MessageType)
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

// AdvanceChannelCopyDiscoveryCursor persists the last source message ID in a
// discovered page. The compare-and-swap rejects stale or non-monotonic workers.
func (s *Store) AdvanceChannelCopyDiscoveryCursor(ctx context.Context, operationID int64, currentID, nextID int) error {
	if operationID <= 0 || currentID < 0 || nextID <= 0 ||
		(currentID == 0 && nextID <= 0) || (currentID > 0 && nextID >= currentID) {
		return ErrInvalidChannelCopyOperation
	}
	res, err := s.db.ExecContext(ctx, `UPDATE channel_copy_operations
		SET discovery_before_id = ?, updated_at = ?
		WHERE id = ? AND discovery_complete = 0 AND discovery_before_id = ?
		  AND status NOT IN ('canceled', 'unknown', 'completed', 'partial_failure', 'failed')`,
		nextID, formatTime(s.now()), operationID, currentID)
	if err != nil {
		return fmt.Errorf("channelstore: advance channel copy history cursor: %w", err)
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

// ChannelCopyItemsPage returns one bounded source-ID-ordered slice.
func (s *Store) ChannelCopyItemsPage(ctx context.Context, operationID int64, status string, limit, offset int) ([]ChannelCopyItem, int, error) {
	if operationID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, ErrInvalidChannelCopyItem
	}
	where := `operation_id = ? AND (? = '' OR status = ?)`
	args := []any{operationID, status, status}
	if status == "errors" {
		where = `operation_id = ? AND status IN ('failed', 'unknown')`
		args = []any{operationID}
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_copy_items WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("channelstore: count channel copy items: %w", err)
	}
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, `SELECT `+channelCopyItemColumns+`
		FROM channel_copy_items WHERE `+where+`
		ORDER BY source_message_id LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("channelstore: page channel copy items: %w", err)
	}
	defer rows.Close()
	var out []ChannelCopyItem
	for rows.Next() {
		item, err := scanChannelCopyItem(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("channelstore: scan channel copy item page: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("channelstore: read channel copy item page: %w", err)
	}
	return out, total, nil
}

// SaveChannelCopyAttemptDiagnostic inserts or updates one attempt snapshot.
// Oldest diagnostics are pruned opportunistically after each write: details
// older than 90 days and rows beyond the 100,000-row hard cap are removed.
func (s *Store) SaveChannelCopyAttemptDiagnostic(ctx context.Context, diagnostic ChannelCopyAttemptDiagnostic) error {
	if diagnostic.OperationID <= 0 || diagnostic.SourceMessageID <= 0 ||
		diagnostic.AttemptNumber <= 0 || strings.TrimSpace(diagnostic.TraceID) == "" ||
		len(diagnostic.DiagnosticsJSON) == 0 || len(diagnostic.DiagnosticsJSON) > 64<<10 {
		return ErrInvalidChannelCopyItem
	}
	var completed any
	if diagnostic.CompletedAt != nil {
		completed = formatTime(*diagnostic.CompletedAt)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO channel_copy_attempt_diagnostics
		(operation_id, source_message_id, attempt_number, trace_id, started_at, completed_at, diagnostics_json)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(operation_id, source_message_id, attempt_number) DO UPDATE SET
			trace_id = excluded.trace_id, started_at = excluded.started_at,
			completed_at = excluded.completed_at, diagnostics_json = excluded.diagnostics_json`,
		diagnostic.OperationID, diagnostic.SourceMessageID, diagnostic.AttemptNumber,
		diagnostic.TraceID, formatTime(diagnostic.StartedAt), completed, diagnostic.DiagnosticsJSON)
	if err != nil {
		return fmt.Errorf("channelstore: save copy attempt diagnostics: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM channel_copy_attempt_diagnostics
		WHERE started_at < ? OR id NOT IN (
			SELECT id FROM channel_copy_attempt_diagnostics ORDER BY id DESC LIMIT 100000
		)`, formatTime(s.now().Add(-90*24*time.Hour))); err != nil {
		return fmt.Errorf("channelstore: prune copy attempt diagnostics: %w", err)
	}
	return nil
}

// ChannelCopyAttemptDiagnostics returns a bounded history for one item.
func (s *Store) ChannelCopyAttemptDiagnostics(ctx context.Context, operationID int64,
	sourceMessageID, limit int) ([]ChannelCopyAttemptDiagnostic, error) {
	if operationID <= 0 || sourceMessageID <= 0 || limit < 1 || limit > 20 {
		return nil, ErrInvalidChannelCopyItem
	}
	rows, err := s.db.QueryContext(ctx, `SELECT operation_id, source_message_id, attempt_number,
		trace_id, started_at, completed_at, diagnostics_json
		FROM channel_copy_attempt_diagnostics
		WHERE operation_id = ? AND source_message_id = ?
		ORDER BY attempt_number DESC LIMIT ?`, operationID, sourceMessageID, limit)
	if err != nil {
		return nil, fmt.Errorf("channelstore: list copy attempt diagnostics: %w", err)
	}
	defer rows.Close()
	var out []ChannelCopyAttemptDiagnostic
	for rows.Next() {
		var item ChannelCopyAttemptDiagnostic
		var started string
		var completed sql.NullString
		if err := rows.Scan(&item.OperationID, &item.SourceMessageID, &item.AttemptNumber,
			&item.TraceID, &started, &completed, &item.DiagnosticsJSON); err != nil {
			return nil, fmt.Errorf("channelstore: scan copy attempt diagnostics: %w", err)
		}
		item.StartedAt = parseTime(started)
		if completed.Valid {
			t := parseTime(completed.String)
			item.CompletedAt = &t
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channelstore: read copy attempt diagnostics: %w", err)
	}
	return out, nil
}

// LatestChannelCopyAttemptDiagnostic reads the latest item attempt, if one
// exists. Historical items without diagnostics remain valid and return found=false.
func (s *Store) LatestChannelCopyAttemptDiagnostic(ctx context.Context, operationID int64,
	sourceMessageID int) (ChannelCopyAttemptDiagnostic, bool, error) {
	rows, err := s.ChannelCopyAttemptDiagnostics(ctx, operationID, sourceMessageID, 1)
	if err != nil || len(rows) == 0 {
		return ChannelCopyAttemptDiagnostic{}, false, err
	}
	return rows[0], true, nil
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
			    last_error_message = ?, updated_at = ?,
			    attempt_count = attempt_count + CASE WHEN ? = 'sending' THEN 1 ELSE 0 END,
			last_attempt_at = CASE WHEN ? = 'sending' THEN ? ELSE last_attempt_at END,
			    copied_at = CASE WHEN ? = 'sent' THEN ? ELSE copied_at END
			WHERE operation_id = ? AND source_message_id = ?
			  AND (? <> 'sending' OR status IN ('pending', 'retrying'))`,
			out.DestinationMessageID, string(out.Status), out.ErrorCode, out.ErrorMessage,
			now, string(out.Status), string(out.Status), now, string(out.Status), now,
			operationID, out.SourceMessageID, string(out.Status))
		if err != nil {
			return fmt.Errorf("channelstore: update channel copy message %d: %w", out.SourceMessageID, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			if out.Status == ChannelCopyItemSending {
				return ErrChannelCopyOperationStateConflict
			}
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
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: begin channel copy state transition: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var current string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM channel_copy_operations WHERE id = ?`, operationID).Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrChannelCopyOperationNotFound
		}
		return fmt.Errorf("channelstore: read channel copy state: %w", err)
	}
	if !validChannelCopyTransition(ChannelCopyStatus(current), status) {
		return ErrChannelCopyOperationStateConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = ?, last_error_code = ?, last_error_message = ?, next_attempt_at = ?,
		    updated_at = ?, completed_at = COALESCE(?, completed_at)
		WHERE id = ? AND status = ?`, string(status), errorCode, errorMessage, next,
		formatTime(now), completed, operationID, current)
	if err != nil {
		return fmt.Errorf("channelstore: update channel copy state: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChannelCopyOperationNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: commit channel copy state: %w", err)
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

func validChannelCopyTransition(from, to ChannelCopyStatus) bool {
	if from == to {
		return true
	}
	switch from {
	case ChannelCopyQueued:
		return to == ChannelCopyRunning || to == ChannelCopyPaused ||
			to == ChannelCopyCanceled || to == ChannelCopyFailed || to == ChannelCopyRetrying
	case ChannelCopyRunning:
		return to == ChannelCopyRetrying || to == ChannelCopyPaused ||
			to == ChannelCopyCanceled || to == ChannelCopyCompleted ||
			to == ChannelCopyPartialFailure || to == ChannelCopyFailed || to == ChannelCopyUnknown
	case ChannelCopyRetrying:
		return to == ChannelCopyRunning || to == ChannelCopyPaused ||
			to == ChannelCopyCanceled || to == ChannelCopyFailed
	case ChannelCopyPaused:
		return to == ChannelCopyQueued || to == ChannelCopyCanceled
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
	op, found, err := s.controlChannelCopyOperation(ctx, userID, publicID, `UPDATE channel_copy_operations
		SET status = 'queued', run_number = run_number + 1, last_error_code = '',
		    last_error_message = '', next_attempt_at = NULL, completed_at = NULL, updated_at = ?
		WHERE user_id = ? AND public_id = ? AND status = 'paused'`,
		ChannelCopyQueued)
	if err != nil || !found || op.Status == ChannelCopyQueued {
		return op, found, err
	}
	return s.resumeUnknownChannelCopyOperation(ctx, userID, publicID)
}

func (s *Store) resumeUnknownChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	if userID <= 0 || strings.TrimSpace(publicID) == "" {
		return ChannelCopyOperation{}, false, ErrInvalidChannelCopyOperation
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: begin unknown channel copy resume: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	op, found, err := channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND public_id = ? AND archived_at IS NULL`,
		userID, strings.TrimSpace(publicID))
	if err != nil || !found {
		return op, found, err
	}
	if op.Status != ChannelCopyUnknown || !op.DiscoveryComplete {
		return op, true, ErrChannelCopyOperationStateConflict
	}
	now := formatTime(s.now())
	res, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = 'queued', run_number = run_number + 1,
		    next_attempt_at = NULL, completed_at = NULL, updated_at = ?
		WHERE id = ? AND user_id = ? AND status = 'unknown'
		  AND discovery_complete = 1
		  AND EXISTS (SELECT 1 FROM channel_copy_items
		              WHERE operation_id = ? AND status = 'pending')`,
		now, op.ID, userID, op.ID)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: queue pending unknown channel copy items: %w", err)
	}
	changed, _ := res.RowsAffected()
	if changed == 0 {
		return op, true, ErrChannelCopyOperationStateConflict
	}
	op, found, err = channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE id = ?`, op.ID)
	if err != nil || !found {
		return op, found, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit unknown channel copy resume: %w", err)
	}
	return op, true, nil
}

// RestoreUnknownChannelCopyResume returns a just-resumed operation to unknown
// when durable enqueueing fails. The run-number guard prevents a stale enqueue
// failure from undoing a later state transition.
func (s *Store) RestoreUnknownChannelCopyResume(ctx context.Context, previous ChannelCopyOperation, runNumber int) error {
	if previous.ID <= 0 || runNumber <= 1 || previous.Status != ChannelCopyUnknown {
		return ErrInvalidChannelCopyOperation
	}
	res, err := s.db.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = 'unknown', last_error_code = ?, last_error_message = ?,
		    next_attempt_at = NULL, completed_at = ?, updated_at = ?
		WHERE id = ? AND run_number = ? AND status = 'queued'`,
		previous.LastErrorCode, previous.LastErrorMessage, nullableTimePtr(previous.CompletedAt),
		formatTime(s.now()), previous.ID, runNumber)
	if err != nil {
		return fmt.Errorf("channelstore: restore unknown channel copy resume: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChannelCopyOperationStateConflict
	}
	return nil
}

func (s *Store) CancelChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	return s.controlChannelCopyOperation(ctx, userID, publicID, `UPDATE channel_copy_operations
		SET status = 'canceled', completed_at = ?, updated_at = ?
		WHERE user_id = ? AND public_id = ? AND status IN ('queued', 'running', 'retrying', 'paused')`,
		ChannelCopyCanceled)
}

// RetryFailedChannelCopyItems resets only confirmed failed items. Unknown
// outcomes remain terminal and are never resent by this action.
func (s *Store) RetryFailedChannelCopyItems(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	if userID <= 0 || strings.TrimSpace(publicID) == "" {
		return ChannelCopyOperation{}, false, ErrInvalidChannelCopyOperation
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: begin channel copy retry: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	op, found, err := channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND public_id = ? AND archived_at IS NULL`,
		userID, strings.TrimSpace(publicID))
	if err != nil || !found {
		return op, found, err
	}
	if !op.DiscoveryComplete || op.Status != ChannelCopyPartialFailure || op.FailedItems == 0 {
		return op, true, ErrChannelCopyOperationStateConflict
	}
	now := formatTime(s.now())
	if _, err := tx.ExecContext(ctx, `UPDATE channel_copy_items
		SET status = 'pending', updated_at = ?
		WHERE operation_id = ? AND status = 'failed'`, now, op.ID); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: reset failed channel copy items: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = 'queued', run_number = run_number + 1,
		    failed_items = 0, last_error_code = '', last_error_message = '',
		    next_attempt_at = NULL, completed_at = NULL, updated_at = ?
		WHERE id = ? AND status = 'partial_failure' AND archived_at IS NULL`, now, op.ID); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: queue failed channel copy items: %w", err)
	}
	op, found, err = channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE id = ?`, op.ID)
	if err != nil || !found {
		return ChannelCopyOperation{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit channel copy retry: %w", err)
	}
	return op, true, nil
}

// RestoreFailedChannelCopyRetry reverses the database side of a retry when
// scheduling its durable queue job fails. The run-number guard prevents an old
// enqueue failure from undoing a later retry.
func (s *Store) RestoreFailedChannelCopyRetry(ctx context.Context, operationID int64, runNumber int) error {
	if operationID <= 0 || runNumber <= 1 {
		return ErrInvalidChannelCopyOperation
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: begin channel copy retry restore: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := formatTime(s.now())
	if _, err := tx.ExecContext(ctx, `UPDATE channel_copy_items
		SET status = 'failed', updated_at = ?
		WHERE operation_id = ? AND status = 'pending'`, now, operationID); err != nil {
		return fmt.Errorf("channelstore: restore failed channel copy items: %w", err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET status = 'partial_failure', failed_items =
		    (SELECT COUNT(*) FROM channel_copy_items WHERE operation_id = ? AND status = 'failed'),
		    last_error_code = 'copy_queue_unavailable',
		    last_error_message = 'The failed messages could not be scheduled for retry.',
		    completed_at = ?, updated_at = ?
		WHERE id = ? AND run_number = ? AND status = 'queued'`,
		operationID, now, now, operationID, runNumber)
	if err != nil {
		return fmt.Errorf("channelstore: restore channel copy operation: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChannelCopyOperationStateConflict
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: commit channel copy retry restore: %w", err)
	}
	return nil
}

// ArchiveChannelCopyOperation hides a terminal operation from queue lists but
// retains its durable record and published-message mappings.
func (s *Store) ArchiveChannelCopyOperation(ctx context.Context, userID int64, publicID string) (ChannelCopyOperation, bool, error) {
	if userID <= 0 || strings.TrimSpace(publicID) == "" {
		return ChannelCopyOperation{}, false, ErrInvalidChannelCopyOperation
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: begin channel copy archive: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	op, found, err := channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE user_id = ? AND public_id = ? AND archived_at IS NULL`,
		userID, strings.TrimSpace(publicID))
	if err != nil || !found {
		return op, found, err
	}
	if !isTerminalChannelCopyStatus(op.Status) {
		return op, true, ErrChannelCopyOperationStateConflict
	}
	now := formatTime(s.now())
	res, err := tx.ExecContext(ctx, `UPDATE channel_copy_operations
		SET archived_at = ?, updated_at = ?
		WHERE id = ? AND user_id = ? AND archived_at IS NULL`, now, now, op.ID, userID)
	if err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: archive channel copy operation: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ChannelCopyOperation{}, false, ErrChannelCopyOperationStateConflict
	}
	op, found, err = channelCopyOperationQuery(ctx, tx, `SELECT `+channelCopyOperationColumns+`
		FROM channel_copy_operations WHERE id = ?`, op.ID)
	if err != nil || !found {
		return ChannelCopyOperation{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelCopyOperation{}, false, fmt.Errorf("channelstore: commit channel copy archive: %w", err)
	}
	return op, true, nil
}

func isTerminalChannelCopyStatus(status ChannelCopyStatus) bool {
	switch status {
	case ChannelCopyCompleted, ChannelCopyPartialFailure, ChannelCopyFailed,
		ChannelCopyUnknown, ChannelCopyCanceled:
		return true
	default:
		return false
	}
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
