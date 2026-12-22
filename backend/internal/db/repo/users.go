// Package repo holds all SQL queries behind typed repository structs.
//
// The repository layer exclusively returns domain types. SQL, pgx types,
// and error mapping never leak past the package boundary.
package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// ErrNotFound is returned when a row lookup misses.
var ErrNotFound = errors.New("not found")

// usersPool is the minimal subset of *pgxpool.Pool used by Users, defined as
// an unexported interface so tests can substitute a fake (mirrors dbPool
// / settingsPool). The concrete *pgxpool.Pool satisfies it.
type usersPool interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Users is the repository for the users table.
type Users struct {
	pool usersPool
}

// NewUsers constructs a Users repository.
func NewUsers(pool *pgxpool.Pool) *Users {
	return &Users{pool: pool}
}

// Count returns the number of users (including disabled ones).
func (r *Users) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// Create inserts a new user and returns the created row.
func (r *Users) Create(ctx context.Context, u *domain.User) (*domain.User, error) {
	const q = `
INSERT INTO users (username, email, password_hash, role, oidc_subject, oidc_issuer)
VALUES ($1, NULLIF($2,''), NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''))
RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, q,
		u.Username, u.Email, u.PasswordHash, string(u.Role),
		u.OIDCSubject, u.OIDCIssuer,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetByID fetches a user by primary key.
func (r *Users) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return r.scanOne(ctx, `WHERE id = $1`, id)
}

// GetByUsername fetches a user by username.
func (r *Users) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	return r.scanOne(ctx, `WHERE username = $1`, username)
}

// GetInitialAdmin returns the earliest-created admin user. Used by headless
// background services (e.g. the Sonarr poller) that must attribute
// auto-created resources to an owner when none is explicitly configured.
// Returns ErrNotFound when no admin exists yet (e.g. before bootstrap).
func (r *Users) GetInitialAdmin(ctx context.Context) (*domain.User, error) {
	return r.scanOne(ctx, `WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1`)
}

// GetByOIDCSubject fetches a user by OIDC issuer + subject.
func (r *Users) GetByOIDCSubject(ctx context.Context, issuer, subject string) (*domain.User, error) {
	return r.scanOne(ctx, `WHERE oidc_issuer = $1 AND oidc_subject = $2`, issuer, subject)
}

func (r *Users) scanOne(ctx context.Context, where string, args ...any) (*domain.User, error) {
	q := `SELECT id, username, COALESCE(email,''), COALESCE(password_hash,''),
                 role, COALESCE(oidc_subject,''), COALESCE(oidc_issuer,''),
                 is_disabled, created_at, updated_at, last_login_at
          FROM users ` + where
	row := r.pool.QueryRow(ctx, q, args...)
	var u domain.User
	var role string
	var lastLogin *time.Time
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash,
		&role, &u.OIDCSubject, &u.OIDCIssuer,
		&u.IsDisabled, &u.CreatedAt, &u.UpdatedAt, &lastLogin,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role = domain.Role(role)
	u.LastLoginAt = lastLogin
	return &u, nil
}

// UpdateLastLogin stamps the user's last_login_at.
func (r *Users) UpdateLastLogin(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET last_login_at = $2, updated_at = now() WHERE id = $1`, id, t)
	return err
}

// UpdatePasswordHash rotates the user's password hash. Used by the
// "change password" flow in the Settings page. Caller is responsible
// for verifying the current password before calling this.
func (r *Users) UpdatePasswordHash(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, id, hash)
	return err
}

// ChangelogSeen returns the newest release the user has seen in the app's
// changelog, or "" when none is recorded yet.
func (r *Users) ChangelogSeen(ctx context.Context, id uuid.UUID) (string, error) {
	var version string
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(changelog_seen_version, '') FROM users WHERE id = $1`, id).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return version, err
}

// MarkChangelogSeen records version (X.Y.Z) as seen. The marker only moves
// forward: a tab that still runs an older build reports an older release, and
// storing it would show the user the same news again. Such a call is not an
// error. The parts are compared as numbers, so 1.10.0 is newer than 1.9.0.
func (r *Users) MarkChangelogSeen(ctx context.Context, id uuid.UUID, version string) error {
	_, err := r.pool.Exec(ctx, `
UPDATE users SET changelog_seen_version = $2::text
WHERE id = $1
  AND (changelog_seen_version IS NULL
       OR string_to_array(changelog_seen_version, '.')::int[] < string_to_array($2::text, '.')::int[])`,
		id, version)
	return err
}
