package repository

import (
	"context"
	"errors"
	"time"

	"user-age-api/db/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error)
	GetByID(ctx context.Context, id int32) (sqlc.User, error)
	List(ctx context.Context, limit int32, offset int32) ([]sqlc.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error)
	Delete(ctx context.Context, id int32) error
}

type postgresUserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) UserRepository {
	return &postgresUserRepository{queries: queries}
}

func timeToPgDate(t time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  t,
		Valid: true,
	}
}

func (r *postgresUserRepository) Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  timeToPgDate(dob),
	})
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrUserNotFound
	}
	return user, err
}

func (r *postgresUserRepository) List(ctx context.Context, limit int32, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *postgresUserRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  timeToPgDate(dob),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrUserNotFound
	}
	return user, err
}

func (r *postgresUserRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}