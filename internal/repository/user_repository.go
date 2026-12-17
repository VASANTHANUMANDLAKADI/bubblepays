package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vasanth/bubblepays/internal/model"
)

type DB interface {
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) // Multiple Rows returned

	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row // Single row returned

	Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) // Describing the result of an executed command, along with an error if something went wrong.
}

type UserRepository struct {
	db DB
}

func NewUserRepository(db DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) error {

	err := r.db.QueryRow(
		ctx,
		`INSERT INTO users(name, email)
		VALUES($1, $2)
		RETURNING id, name, email, created_at, updated_at`,
		user.Name,
		user.Email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return err
}

func (r *UserRepository) GetUsers(ctx context.Context) ([]model.User, error) {

	rows, err := r.db.Query(
		ctx,
		`SELECT id, name, email, created_at, updated_at
		FROM users
		ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)

	for rows.Next() {
		var user model.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int64) (model.User, error) {

	var user model.User

	err := r.db.QueryRow(
		ctx,
		`SELECT id, name, email, created_at, updated_at
		FROM users
		WHERE id = $1`,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return user, err
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) error {

	err := r.db.QueryRow(
		ctx,
		`UPDATE users
		SET name = $1, email = $2
		WHERE id = $3
		RETURNING id, name, email, created_at, updated_at`,
		user.Name,
		user.Email,
		user.ID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return err
}

func (r *UserRepository) DeleteUser(ctx context.Context, id int64) error {

	result, err := r.db.Exec(
		ctx,
		`DELETE FROM users
		WHERE id = $1`,
		id,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
