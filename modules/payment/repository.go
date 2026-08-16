package payment

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("payment method not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(req CreateRequest) (*PaymentMethod, error) {
	const query = `
		INSERT INTO payment_methods (
			name,
			is_active
		)
		VALUES (
			$1,
			COALESCE($2, TRUE)
		)
		RETURNING
			id,
			name,
			is_active,
			created_at,
			updated_at
	`

	var paymentMethod PaymentMethod

	err := r.db.QueryRow(
		query,
		req.Name,
		req.IsActive,
	).Scan(
		&paymentMethod.ID,
		&paymentMethod.Name,
		&paymentMethod.IsActive,
		&paymentMethod.CreatedAt,
		&paymentMethod.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create payment method: %w", err)
	}

	return &paymentMethod, nil
}

func (r *Repository) FindAll() ([]PaymentMethod, error) {
	const query = `
		SELECT
			id,
			name,
			is_active,
			created_at,
			updated_at
		FROM payment_methods
		ORDER BY id
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("find payment methods: %w", err)
	}
	defer rows.Close()

	paymentMethods := make([]PaymentMethod, 0)

	for rows.Next() {
		var paymentMethod PaymentMethod

		if err := rows.Scan(
			&paymentMethod.ID,
			&paymentMethod.Name,
			&paymentMethod.IsActive,
			&paymentMethod.CreatedAt,
			&paymentMethod.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment method: %w", err)
		}

		paymentMethods = append(paymentMethods, paymentMethod)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payment methods: %w", err)
	}

	return paymentMethods, nil
}

func (r *Repository) FindByID(id int) (*PaymentMethod, error) {
	const query = `
		SELECT
			id,
			name,
			is_active,
			created_at,
			updated_at
		FROM payment_methods
		WHERE id = $1
	`

	var paymentMethod PaymentMethod

	err := r.db.QueryRow(query, id).Scan(
		&paymentMethod.ID,
		&paymentMethod.Name,
		&paymentMethod.IsActive,
		&paymentMethod.CreatedAt,
		&paymentMethod.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find payment method: %w", err)
	}

	return &paymentMethod, nil
}

func (r *Repository) Update(id int, req UpdateRequest) (*PaymentMethod, error) {
	const query = `
		UPDATE payment_methods
		SET
			name = COALESCE($1, name),
			is_active = COALESCE($2, is_active),
			updated_at = NOW()
		WHERE id = $3
		RETURNING
			id,
			name,
			is_active,
			created_at,
			updated_at
	`

	var paymentMethod PaymentMethod

	err := r.db.QueryRow(
		query,
		req.Name,
		req.IsActive,
		id,
	).Scan(
		&paymentMethod.ID,
		&paymentMethod.Name,
		&paymentMethod.IsActive,
		&paymentMethod.CreatedAt,
		&paymentMethod.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("update payment method: %w", err)
	}

	return &paymentMethod, nil
}

func (r *Repository) Delete(id int) error {
	const query = `
		DELETE FROM payment_methods
		WHERE id = $1
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete payment method: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted payment method: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
