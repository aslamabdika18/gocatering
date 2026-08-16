package seed

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/aslamabdika18/gocatering/config"
	"golang.org/x/crypto/bcrypt"
)

func Admin(db *sql.DB, cfg *config.Config) error {
	name := strings.TrimSpace(cfg.AdminName)
	email := strings.ToLower(strings.TrimSpace(cfg.AdminEmail))
	password := cfg.AdminPassword

	// Admin bootstrap is optional.
	// If all admin variables are empty, skip bootstrap.
	if name == "" && email == "" && password == "" {
		return nil
	}

	if name == "" || email == "" || password == "" {
		return errors.New(
			"ADMIN_NAME, ADMIN_EMAIL, and ADMIN_PASSWORD must all be set",
		)
	}

	const findQuery = `
		SELECT id
		FROM users
		WHERE email = $1
	`

	var userID int

	err := db.QueryRow(
		findQuery,
		email,
	).Scan(&userID)

	if err == nil {
		return nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check admin: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	const insertQuery = `
		INSERT INTO users (
			name,
			email,
			password,
			role
		)
		VALUES ($1, $2, $3, 'admin')
	`

	_, err = db.Exec(
		insertQuery,
		name,
		email,
		string(hashedPassword),
	)

	if err != nil {
		return fmt.Errorf("create admin: %w", err)
	}

	fmt.Printf("admin user created: %s\n", email)

	return nil
}
