package order

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrNotFound          = errors.New("order not found")
	ErrMenuNotFound      = errors.New("menu not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(userID int, req CreateRequest) (*Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	order := &Order{
		UserID: userID,
		Status: "pending",
		Items:  make([]OrderItem, 0, len(req.Items)),
	}

	for _, itemReq := range req.Items {
		var price int64
		var stock int

		const menuQuery = `
			SELECT
				price,
				stock
			FROM menu_items
			WHERE id = $1
			FOR UPDATE
		`

		err = tx.QueryRow(
			menuQuery,
			itemReq.MenuItemID,
		).Scan(
			&price,
			&stock,
		)

		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMenuNotFound
		}

		if err != nil {
			return nil, fmt.Errorf("find menu: %w", err)
		}

		if stock < itemReq.Qty {
			return nil, ErrInsufficientStock
		}

		subtotal := price * int64(itemReq.Qty)

		order.TotalPrice += subtotal

		order.Items = append(order.Items, OrderItem{
			MenuItemID: itemReq.MenuItemID,
			Qty:        itemReq.Qty,
			Subtotal:   subtotal,
		})

		const updateStockQuery = `
			UPDATE menu_items
			SET
				stock = stock - $1,
				updated_at = NOW()
			WHERE id = $2
		`

		_, err = tx.Exec(
			updateStockQuery,
			itemReq.Qty,
			itemReq.MenuItemID,
		)

		if err != nil {
			return nil, fmt.Errorf("update menu stock: %w", err)
		}
	}

	const orderQuery = `
		INSERT INTO orders (
			user_id,
			order_date,
			status,
			total_price
		)
		VALUES ($1, CURRENT_DATE, $2, $3)
		RETURNING
			id,
			order_date,
			created_at,
			updated_at
	`

	err = tx.QueryRow(
		orderQuery,
		order.UserID,
		order.Status,
		order.TotalPrice,
	).Scan(
		&order.ID,
		&order.OrderDate,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	const itemQuery = `
		INSERT INTO order_items (
			order_id,
			menu_item_id,
			qty,
			subtotal
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id,
			created_at,
			updated_at
	`

	for i := range order.Items {
		item := &order.Items[i]

		err = tx.QueryRow(
			itemQuery,
			order.ID,
			item.MenuItemID,
			item.Qty,
			item.Subtotal,
		).Scan(
			&item.ID,
			&item.CreatedAt,
			&item.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("create order item: %w", err)
		}

		item.OrderID = order.ID
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit order transaction: %w", err)
	}

	return order, nil
}

func (r *Repository) FindAll(userID int, role string) ([]Order, error) {
	const query = `
		SELECT
			id,
			user_id,
			order_date,
			status,
			total_price,
			created_at,
			updated_at
		FROM orders
		WHERE ($1 = 'admin' OR user_id = $2)
		ORDER BY id
	`

	rows, err := r.db.Query(
		query,
		role,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("find orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)

	for rows.Next() {
		var order Order

		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.OrderDate,
			&order.Status,
			&order.TotalPrice,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		order.Items = make([]OrderItem, 0)

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}

	return orders, nil
}

func (r *Repository) FindByID(
	id int,
	userID int,
	role string,
) (*Order, error) {
	const orderQuery = `
		SELECT
			id,
			user_id,
			order_date,
			status,
			total_price,
			created_at,
			updated_at
		FROM orders
		WHERE id = $1
		  AND ($2 = 'admin' OR user_id = $3)
	`

	var order Order

	err := r.db.QueryRow(
		orderQuery,
		id,
		role,
		userID,
	).Scan(
		&order.ID,
		&order.UserID,
		&order.OrderDate,
		&order.Status,
		&order.TotalPrice,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find order: %w", err)
	}

	const itemQuery = `
		SELECT
			id,
			order_id,
			menu_item_id,
			qty,
			subtotal,
			created_at,
			updated_at
		FROM order_items
		WHERE order_id = $1
		ORDER BY id
	`

	rows, err := r.db.Query(
		itemQuery,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("find order items: %w", err)
	}
	defer rows.Close()

	order.Items = make([]OrderItem, 0)

	for rows.Next() {
		var item OrderItem

		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.MenuItemID,
			&item.Qty,
			&item.Subtotal,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}

		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return &order, nil
}

func (r *Repository) UpdateStatus(id int, status string) (*Order, error) {
	const query = `
		UPDATE orders
		SET
			status = $1,
			updated_at = NOW()
		WHERE id = $2
		RETURNING
			id,
			user_id,
			order_date,
			status,
			total_price,
			created_at,
			updated_at
	`

	var order Order

	err := r.db.QueryRow(
		query,
		status,
		id,
	).Scan(
		&order.ID,
		&order.UserID,
		&order.OrderDate,
		&order.Status,
		&order.TotalPrice,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("update order status: %w", err)
	}

	order.Items = make([]OrderItem, 0)

	return &order, nil
}
