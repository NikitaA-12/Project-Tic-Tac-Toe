package repository

import (
	"context"
	"myapp/internal/domain/model"
)

type UserRepository interface {
	Save(ctx context.Context, user model.User) error
	GetByLogin(ctx context.Context, login string) (model.User, error)
	GetByID(ctx context.Context, id string) (model.User, error)
	Exists(ctx context.Context, login string) (bool, error)
}
