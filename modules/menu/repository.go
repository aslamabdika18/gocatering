package menu

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("menu not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(menu *Menu) error {
	const query = `
		INSERT INTO menu_items (
			category_id,
			name,
			description,
			price,
			stock
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		menu.CategoryID,
		menu.Name,
		menu.Description,
		menu.Price,
		menu.Stock,
	).Scan(
		&menu.ID,
		&menu.CreatedAt,
		&menu.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create menu: %w", err)
	}

	return nil
}

func (r *Repository) FindAll() ([]Menu, error) {
	const query = `
		SELECT
			id,
			category_id,
			name,
			description,
			price,
			stock,
			created_at,
			updated_at
		FROM menu_items
		ORDER BY id
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("find menus: %w", err)
	}
	defer rows.Close()

	menus := make([]Menu, 0)

	for rows.Next() {
		var menu Menu

		if err := rows.Scan(
			&menu.ID,
			&menu.CategoryID,
			&menu.Name,
			&menu.Description,
			&menu.Price,
			&menu.Stock,
			&menu.CreatedAt,
			&menu.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan menu: %w", err)
		}

		menus = append(menus, menu)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate menus: %w", err)
	}

	return menus, nil
}

func (r *Repository) FindByID(id int) (*Menu, error) {
	const query = `
		SELECT
			id,
			category_id,
			name,
			description,
			price,
			stock,
			created_at,
			updated_at
		FROM menu_items
		WHERE id = $1
	`

	var menu Menu

	err := r.db.QueryRow(query, id).Scan(
		&menu.ID,
		&menu.CategoryID,
		&menu.Name,
		&menu.Description,
		&menu.Price,
		&menu.Stock,
		&menu.CreatedAt,
		&menu.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find menu: %w", err)
	}

	return &menu, nil
}

func (r *Repository) Update(id int, req UpdateRequest) (*Menu, error) {
	const query = `
		UPDATE menu_items
		SET
			category_id = COALESCE($1, category_id),
			name = COALESCE($2, name),
			description = COALESCE($3, description),
			price = COALESCE($4, price),
			stock = COALESCE($5, stock),
			updated_at = NOW()
		WHERE id = $6
		RETURNING
			id,
			category_id,
			name,
			description,
			price,
			stock,
			created_at,
			updated_at
	`

	var menu Menu

	err := r.db.QueryRow(
		query,
		req.CategoryID,
		req.Name,
		req.Description,
		req.Price,
		req.Stock,
		id,
	).Scan(
		&menu.ID,
		&menu.CategoryID,
		&menu.Name,
		&menu.Description,
		&menu.Price,
		&menu.Stock,
		&menu.CreatedAt,
		&menu.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("update menu: %w", err)
	}

	return &menu, nil
}

func (r *Repository) Delete(id int) error {
	const query = `
		DELETE FROM menu_items
		WHERE id = $1
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete menu: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted menu: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
