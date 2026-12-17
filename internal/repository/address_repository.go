package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/vasanth/bubblepays/internal/model"
)

type AddressRepository struct {
	db DB
}

func NewAddressRepository(db DB) *AddressRepository {
	return &AddressRepository{
		db: db,
	}
}

func (r *AddressRepository) CreateAddress(ctx context.Context, address *model.Address) error {

	err := r.db.QueryRow(
		ctx,
		`INSERT INTO addresses(user_id, street, city, state, postal_code)
		VALUES($1, $2, $3, $4, $5)
		RETURNING id, user_id, street, city, state, postal_code, created_at, updated_at`,
		address.UserID,
		address.Street,
		address.City,
		address.State,
		address.PostalCode,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Street,
		&address.City,
		&address.State,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	return err
}

func (r *AddressRepository) GetAddresses(ctx context.Context) ([]model.Address, error) {

	rows, err := r.db.Query(
		ctx,
		`SELECT id, user_id, street, city, state, postal_code, created_at, updated_at
		FROM addresses
		ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addresses := make([]model.Address, 0)

	for rows.Next() {
		var address model.Address

		err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.Street,
			&address.City,
			&address.State,
			&address.PostalCode,
			&address.CreatedAt,
			&address.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		addresses = append(addresses, address)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return addresses, nil
}

func (r *AddressRepository) GetAddressByID(ctx context.Context, id int64) (model.Address, error) {

	var address model.Address

	err := r.db.QueryRow(
		ctx,
		`SELECT id, user_id, street, city, state, postal_code, created_at, updated_at
		FROM addresses
		WHERE id = $1`,
		id,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Street,
		&address.City,
		&address.State,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	return address, err
}

func (r *AddressRepository) UpdateAddress(ctx context.Context, address *model.Address) error {

	err := r.db.QueryRow(
		ctx,
		`UPDATE addresses
		SET user_id = $1, street = $2, city = $3, state = $4, postal_code = $5
		WHERE id = $6
		RETURNING id, user_id, street, city, state, postal_code, created_at, updated_at`,
		address.UserID,
		address.Street,
		address.City,
		address.State,
		address.PostalCode,
		address.ID,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Street,
		&address.City,
		&address.State,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	return err
}

func (r *AddressRepository) DeleteAddress(ctx context.Context, id int64) error {

	result, err := r.db.Exec(
		ctx,
		`DELETE FROM addresses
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
