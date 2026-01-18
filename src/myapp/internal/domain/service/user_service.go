package service

import (
	"context"
	"myapp/internal/domain/model"
)

type UserService interface {
	Register(ctx context.Context, login, password string) (string, error)
	Authenticate(ctx context.Context, login, password string) (string, error)
	GetUserByID(ctx context.Context, userID string) (model.User, error)
	ValidateCredentials(login, password string) error
}
