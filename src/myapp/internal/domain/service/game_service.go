package service

import (
	"context"
	"myapp/internal/domain/model"
)

type GameService interface {
	// Основные методы игры
	ValidateBoard(newBoard, previousBoard model.Board) bool
	IsGameOver(board model.Board) (over bool, winner int)
	GetNextMove(game model.Game) (row int, col int)

	// Методы работы с хранилищем
	SaveGame(ctx context.Context, game model.Game) error
	GetGame(ctx context.Context, id string) (model.Game, error)

	// Методы для работы с пользователями
	CreateGame(ctx context.Context, userID string, gameType model.GameType) (model.Game, error)
	GetUserGames(ctx context.Context, userID string) ([]model.Game, error)

	// Новые методы для многопользовательской игры
	JoinGame(ctx context.Context, gameID, userID string) (model.Game, error)
	GetAvailableGames(ctx context.Context) ([]model.Game, error)
	MakeMove(ctx context.Context, gameID, userID string, row, col int) (model.Game, error)
}
