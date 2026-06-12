package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/varun/ainyx-backend/db/sqlc"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("user not found")

// UserRepository defines the data-access contract for the users domain.
// Depending on the concrete type behind the interface, the implementation
// may be backed by PostgreSQL (production) or an in-memory map (tests).
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error)
	GetByID(ctx context.Context, id int64) (sqlc.User, error)
	Update(ctx context.Context, id int64, name string, dob time.Time) (sqlc.User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int32) ([]sqlc.User, error)
	Count(ctx context.Context) (int64, error)
}

// postgresUserRepository is the production implementation backed by SQLC + lib/pq.
type postgresUserRepository struct {
	q *sqlc.Queries
}

// NewPostgresUserRepository constructs a repository using the provided *sql.DB.
func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{q: sqlc.New(db)}
}

func (r *postgresUserRepository) Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error) {
	return r.q.CreateUser(ctx, name, dob)
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id int64) (sqlc.User, error) {
	u, err := r.q.GetUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (r *postgresUserRepository) Update(ctx context.Context, id int64, name string, dob time.Time) (sqlc.User, error) {
	u, err := r.q.UpdateUser(ctx, name, dob, id)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (r *postgresUserRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteUser(ctx, id)
}

func (r *postgresUserRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.q.ListUsers(ctx, sqlc.ListUsersParams{Limit: limit, Offset: offset})
}

func (r *postgresUserRepository) Count(ctx context.Context) (int64, error) {
	return r.q.CountUsers(ctx)
}
