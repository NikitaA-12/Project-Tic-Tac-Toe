package service

import (
	"context"
)

type AuthService interface {
	SignUp(ctx context.Context, login, password string) (bool, error)
	SignIn(ctx context.Context, login, password string) (string, string, error) // возвращает userID и token
	ValidateToken(ctx context.Context, token string) (string, error)
}
