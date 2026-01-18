package repository

import (
	"context"
	"myapp/internal/domain/model"
)

type GameRepository interface {
	Save(ctx context.Context, game model.Game) error
	GetByID(ctx context.Context, id string) (model.Game, error)
	GetByUserID(ctx context.Context, userID string) ([]model.Game, error)
	GetWaitingGames(ctx context.Context) ([]model.Game, error)
	GetUserActiveGames(ctx context.Context, userID string) ([]model.Game, error)
	GetAll(ctx context.Context) ([]model.Game, error)
	Exists(ctx context.Context, id string) (bool, error)
	Delete(ctx context.Context, id string) error
}
