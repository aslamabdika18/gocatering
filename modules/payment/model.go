package payment

import "time"

type PaymentMethod struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=100"`
	IsActive *bool  `json:"is_active"`
}

type UpdateRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=3,max=100"`
	IsActive *bool   `json:"is_active"`
}
