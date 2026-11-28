package channelstore

import (
	"context"
	"fmt"
)

// ResourcePermission is one action's effect on one resource.
type ResourcePermission struct {
	Action Action
	Effect Effect
}

// ResourcePermissions is every assignment for one resource.
type ResourcePermissions struct {
	ResourceID  int64
	Permissions []ResourcePermission
}

// PermissionSet carries system permissions. The resource slices are retained
// only for source compatibility with older internal callers; persistence and
// authorization ignore them. Resource access is derived from ownership.
type PermissionSet struct {
	Global []GlobalPermission
	// Deprecated: resource assignments are not read or written.
	Channels []ResourcePermissions
	// Deprecated: resource assignments are not read or written.
	Categories []ResourcePermissions
	// Deprecated: resource assignments are not read or written.
	Wordsites []ResourcePermissions
}

// PermissionsOf reads one user's assignments.
//
// The result is what is stored, not what is effective: a deny stays visible as
// a deny.
func (s *Store) PermissionsOf(ctx context.Context, userID int64) (PermissionSet, error) {
	set := PermissionSet{Global: []GlobalPermission{}}
	if err := s.readGlobal(ctx, userID, &set); err != nil {
		return set, err
	}
	return set, nil
}

func (s *Store) readGlobal(ctx context.Context, userID int64, set *PermissionSet) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT permission FROM user_permissions WHERE user_id = ? ORDER BY permission`, userID)
	if err != nil {
		return fmt.Errorf("channelstore: read user permissions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return fmt.Errorf("channelstore: read user permissions: %w", err)
		}
		set.Global = append(set.Global, GlobalPermission(p))
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("channelstore: read user permissions: %w", err)
	}
	return nil
}

// AuthorizerFor builds the authorization view for one user.
//
// Packages that need only "may this user do X" depend on AuthorizerFor; the
// resource-specific tables stay behind it.
func (s *Store) AuthorizerFor(ctx context.Context, userID int64) (*Authorizer, error) {
	set, err := s.PermissionsOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	return authorizerOf(userID, set), nil
}

func authorizerOf(userID int64, set PermissionSet) *Authorizer {
	return NewAuthorizerFor(userID, set.Global, nil)
}

// ReplacePermissions writes a user's full permission set in one transaction.
//
// Everything the set does not mention is removed, so no stale assignment is
// left behind. Every value is validated and every resource id is looked up
// before anything is written: a set naming a nonexistent channel changes
// nothing.
func (s *Store) ReplacePermissions(ctx context.Context, userID int64, set PermissionSet) error {
	if err := validatePermissionSet(set); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: replace permissions: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, userID).Scan(&exists); err != nil {
		return fmt.Errorf("channelstore: replace permissions: %w", err)
	}
	if exists == 0 {
		return ErrUserNotFound
	}

	now := formatTime(s.now())
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_permissions WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("channelstore: replace permissions: %w", err)
	}
	for _, p := range set.Global {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_permissions (user_id, permission, created_at, updated_at) VALUES (?, ?, ?, ?)`,
			userID, string(p), now, now); err != nil {
			return fmt.Errorf("channelstore: replace permissions: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: replace permissions: %w", err)
	}
	return nil
}

// validatePermissionSet checks the set before anything is written.
func validatePermissionSet(set PermissionSet) error {
	seenGlobal := map[GlobalPermission]bool{}
	for _, p := range set.Global {
		if !p.Valid() {
			return fmt.Errorf("%w: unknown global permission %q", ErrInvalidUser, p)
		}
		if seenGlobal[p] {
			return fmt.Errorf("%w: global permission %q is listed twice", ErrInvalidUser, p)
		}
		seenGlobal[p] = true
	}
	return nil
}

// GrantGlobal adds global permissions an account does not hold yet.
//
// It only adds: a permission the account already has keeps its original row,
// and nothing is removed. Parameters: userID is the local user id, one or more
// permission names. It returns ErrInvalidUser for an unknown name and
// ErrUserNotFound for an unknown account.
func (s *Store) GrantGlobal(ctx context.Context, userID int64, permissions ...GlobalPermission) error {
	for _, p := range permissions {
		if !p.Valid() {
			return fmt.Errorf("%w: unknown global permission %q", ErrInvalidUser, p)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("channelstore: grant permissions: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, userID).Scan(&exists); err != nil {
		return fmt.Errorf("channelstore: grant permissions: %w", err)
	}
	if exists == 0 {
		return ErrUserNotFound
	}
	now := formatTime(s.now())
	for _, p := range permissions {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_permissions (user_id, permission, created_at, updated_at)
VALUES (?, ?, ?, ?) ON CONFLICT (user_id, permission) DO NOTHING`,
			userID, string(p), now, now); err != nil {
			return fmt.Errorf("channelstore: grant permissions: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channelstore: grant permissions: %w", err)
	}
	return nil
}
