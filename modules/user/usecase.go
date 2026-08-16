package user

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Usecase struct {
	repository *Repository
	jwtSecret  string
}

func NewUsecase(repository *Repository, jwtSecret string) *Usecase {
	return &Usecase{
		repository: repository,
		jwtSecret:  jwtSecret,
	}
}

func (u *Usecase) Register(req RegisterRequest) (*User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     "customer",
	}

	if err := u.repository.Create(user); err != nil {
		return nil, err
	}

	user.Password = ""

	return user, nil
}

func (u *Usecase) Login(req LoginRequest) (*LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := u.repository.FindByEmail(email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidCredential
		}

		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return nil, ErrInvalidCredential
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": user.ID,
			"role":    user.Role,
			"iat":     time.Now().Unix(),
			"exp":     time.Now().Add(24 * time.Hour).Unix(),
		},
	)

	signedToken, err := token.SignedString(
		[]byte(u.jwtSecret),
	)
	if err != nil {
		return nil, fmt.Errorf("sign jwt: %w", err)
	}

	user.Password = ""

	return &LoginResponse{
		Token: signedToken,
		User:  *user,
	}, nil
}
