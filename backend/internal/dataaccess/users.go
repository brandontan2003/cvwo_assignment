// Package dataaccess holds all SQL. It reads and writes models, never DTOs.
package dataaccess

import (
	"context"
	"errors"
	"fmt"

	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("user not found")
	ErrUsernameTaken = errors.New("username already taken")
)

// UserStore reads and writes the users table.
type UserStore struct{ db *pgxpool.Pool }

func NewUserStore(db *pgxpool.Pool) *UserStore { return &UserStore{db: db} }

const pgUniqueViolation = "23505"

// userColumns must list exactly the db-tagged fields of models.User,
// because pgx.RowToStructByName matches them strictly in both directions.
const userColumns = `user_id, display_name, username, is_deleted, password_hash, google_sub, created_at, updated_at`

func (s *UserStore) CreateUser(ctx context.Context, u models.User) (models.User, error) {
	rows, _ := s.db.Query(ctx,
		`INSERT INTO users (user_id, username, display_name, password_hash)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+userColumns,
		u.UserID, u.Username, u.DisplayName, u.PasswordHash)

	created, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.User])
	if isUniqueViolation(err) {
		return models.User{}, ErrUsernameTaken
	}
	if err != nil {
		return models.User{}, fmt.Errorf("insert user: %w", err)
	}
	return created, nil
}

// GetUserByID returns an active (not deleted) user.
func (s *UserStore) GetUserByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	rows, _ := s.db.Query(ctx,
		`SELECT `+userColumns+` FROM users WHERE user_id = $1 AND is_deleted = false`, id)
	return collectOneUser(rows)
}

// GetUserByUsername matches case-insensitively, the same way the unique index does.
func (s *UserStore) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	rows, _ := s.db.Query(ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(username) = lower($1) AND is_deleted = false`, username)
	return collectOneUser(rows)
}

// UpdateDisplayName sets display_name (nil clears it) for an active user.
// updated_at moves only when the name really changes.
// The ::varchar casts are needed so Postgres accepts $2 used twice.
func (s *UserStore) UpdateDisplayName(ctx context.Context, id uuid.UUID, displayName *string) (models.User, error) {
	rows, _ := s.db.Query(ctx,
		`UPDATE users
		 SET display_name = $2::varchar,
		     updated_at = CASE WHEN display_name IS DISTINCT FROM $2::varchar THEN now() ELSE updated_at END
		 WHERE user_id = $1 AND is_deleted = false
		 RETURNING `+userColumns,
		id, displayName)
	return collectOneUser(rows)
}

// collectOneUser maps exactly one row, turning "no rows" into ErrNotFound.
// pgx defers query errors to the rows object, so callers may ignore Query's
// error: CollectExactlyOneRow returns it.
func collectOneUser(rows pgx.Rows) (models.User, error) {
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("query user: %w", err)
	}
	return u, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}
