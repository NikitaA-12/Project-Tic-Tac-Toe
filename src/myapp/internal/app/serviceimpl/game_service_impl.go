package serviceimpl

import (
	"context"
	"fmt"
	"math"
	"myapp/internal/domain/model"
	"myapp/internal/domain/repository"
	"myapp/internal/domain/service"
	"time"

	"github.com/google/uuid"
)

type GameServiceImpl struct {
	repo        repository.GameRepository
	userService service.UserService
}

func NewGameService(repo repository.GameRepository, userService service.UserService) *GameServiceImpl {
	return &GameServiceImpl{
		repo:        repo,
		userService: userService,
	}
}

// parseUUID - helper для парсинга UUID с ошибкой
func (s *GameServiceImpl) parseUUID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid UUID: %w", err)
	}
	return parsed, nil
}

// ========== Основные методы игры ==========

// Проверяет валидность доски
func (s *GameServiceImpl) ValidateBoard(newBoard, previousBoard model.Board) bool {
	return model.ValidateBoard(newBoard, previousBoard)
}

// Проверяет закончилась ли игра
func (s *GameServiceImpl) IsGameOver(board model.Board) (over bool, winner int) {
	return model.IsGameOver(board)
}

// Вычисляет следующий ход для компьютера
func (s *GameServiceImpl) GetNextMove(game model.Game) (int, int) {
	bestScore := math.Inf(-1)
	bestRow, bestCol := -1, -1
	board := game.Board

	for row := 0; row < model.BoardSize; row++ {
		for col := 0; col < model.BoardSize; col++ {
			if board[row][col] == model.Empty {
				board[row][col] = model.PlayerO
				score := s.minimax(board, false)
				board[row][col] = model.Empty

				if score > bestScore {
					bestScore = score
					bestRow = row
					bestCol = col
				}
			}
		}
	}

	if bestRow == -1 || bestCol == -1 {
		// Fallback: найти первую доступную клетку
		for row := 0; row < model.BoardSize; row++ {
			for col := 0; col < model.BoardSize; col++ {
				if board[row][col] == model.Empty {
					return row, col
				}
			}
		}
	}

	return bestRow, bestCol
}

// ========== Методы работы с хранилищем ==========

// Сохраняет игру
func (s *GameServiceImpl) SaveGame(ctx context.Context, game model.Game) error {
	return s.repo.Save(ctx, game)
}

// Получает игру по ID
func (s *GameServiceImpl) GetGame(ctx context.Context, id string) (model.Game, error) {
	return s.repo.GetByID(ctx, id)
}

// ========== Методы для работы с пользователями ==========

// Ссоздает игру (против компьютера или другого игрока)
func (s *GameServiceImpl) CreateGame(ctx context.Context, userID string, gameType model.GameType) (model.Game, error) {
	userUUID, err := s.parseUUID(userID)
	if err != nil {
		return model.Game{}, err
	}

	game := model.Game{
		ID:          uuid.New(),
		UserID:      userUUID,
		PlayerXID:   userUUID,
		PlayerOID:   uuid.Nil,
		CurrentTurn: userUUID,
		Board:       model.Board{},
		Status:      model.GameStatusWaiting,
		Type:        gameType,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if gameType == model.GameTypeVsComputer {
		game.Status = model.GameStatusPlaying
	}

	if err := s.repo.Save(ctx, game); err != nil {
		return model.Game{}, err
	}

	return game, nil
}

// Получает все игры пользователя
func (s *GameServiceImpl) GetUserGames(ctx context.Context, userID string) ([]model.Game, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// ========== Методы для многопользовательской игры ==========

// Присоединяется к игре
func (s *GameServiceImpl) JoinGame(ctx context.Context, gameID, userID string) (model.Game, error) {
	game, err := s.repo.GetByID(ctx, gameID)
	if err != nil {
		return model.Game{}, fmt.Errorf("game not found: %w", err)
	}

	userUUID, err := s.parseUUID(userID)
	if err != nil {
		return model.Game{}, err
	}

	if game.Status != model.GameStatusWaiting {
		return model.Game{}, fmt.Errorf("game is not waiting for players")
	}

	if game.PlayerXID == userUUID {
		return model.Game{}, fmt.Errorf("you are already in this game")
	}

	game.PlayerOID = userUUID
	game.Status = model.GameStatusPlaying
	game.UpdatedAt = time.Now()

	if err := s.repo.Save(ctx, game); err != nil {
		return model.Game{}, err
	}

	return game, nil
}

// Получает доступные игры для присоединения
func (s *GameServiceImpl) GetAvailableGames(ctx context.Context) ([]model.Game, error) {
	return s.repo.GetWaitingGames(ctx)
}

// Делает ход
func (s *GameServiceImpl) MakeMove(ctx context.Context, gameID, userID string, row, col int) (model.Game, error) {
	game, err := s.repo.GetByID(ctx, gameID)
	if err != nil {
		return model.Game{}, fmt.Errorf("game not found: %w", err)
	}

	userUUID, err := s.parseUUID(userID)
	if err != nil {
		return model.Game{}, err
	}

	if game.CurrentTurn != userUUID {
		return model.Game{}, fmt.Errorf("not your turn")
	}

	if game.Status != model.GameStatusPlaying {
		return model.Game{}, fmt.Errorf("game is not active")
	}

	if row < 0 || row >= model.BoardSize || col < 0 || col >= model.BoardSize {
		return model.Game{}, fmt.Errorf("invalid move position")
	}

	if game.Board[row][col] != model.Empty {
		return model.Game{}, fmt.Errorf("cell is already occupied")
	}

	playerSymbol := game.GetPlayerSymbol(userUUID)
	game.Board[row][col] = playerSymbol

	// Обработка после хода
	s.processAfterMove(&game)

	game.UpdatedAt = time.Now()

	if err := s.repo.Save(ctx, game); err != nil {
		return model.Game{}, err
	}

	return game, nil
}

// ========== Вспомогательные методы ==========

// Обрабатывает состояние после хода
func (s *GameServiceImpl) processAfterMove(game *model.Game) {
	over, winner := model.IsGameOver(game.Board)
	if over {
		game.Status = model.GameStatusFinished
		if winner != model.Empty {
			game.WinnerID = game.GetPlayerID(winner)
		} else {
			game.Status = model.GameStatusDraw
		}
		return
	}

	// Передать ход следующему игроку
	if game.CurrentTurn == game.PlayerXID {
		game.CurrentTurn = game.PlayerOID
	} else {
		game.CurrentTurn = game.PlayerXID
	}

	// Ход компьютера, если применимо
	if game.Type == model.GameTypeVsComputer && game.CurrentTurn == game.PlayerOID {
		row, col := s.GetNextMove(*game)
		game.Board[row][col] = model.PlayerO
		// Рекурсивно проверить снова
		s.processAfterMove(game)
	}
}

// minimax - рекурсивный алгоритм minimax
func (s *GameServiceImpl) minimax(board model.Board, isMaximizing bool) float64 {
	over, winner := model.IsGameOver(board)
	if over {
		switch winner {
		case model.PlayerO:
			return 1
		case model.PlayerX:
			return -1
		default:
			return 0
		}
	}

	if isMaximizing {
		bestScore := math.Inf(-1)
		for row := 0; row < model.BoardSize; row++ {
			for col := 0; col < model.BoardSize; col++ {
				if board[row][col] == model.Empty {
					board[row][col] = model.PlayerO
					score := s.minimax(board, false)
					board[row][col] = model.Empty
					if score > bestScore {
						bestScore = score
					}
				}
			}
		}
		return bestScore
	} else {
		bestScore := math.Inf(1)
		for row := 0; row < model.BoardSize; row++ {
			for col := 0; col < model.BoardSize; col++ {
				if board[row][col] == model.Empty {
					board[row][col] = model.PlayerX
					score := s.minimax(board, true)
					board[row][col] = model.Empty
					if score < bestScore {
						bestScore = score
					}
				}
			}
		}
		return bestScore
	}
}

// ========== Дополнительные методы ==========

// Получает информацию о пользователе по UUID
func (s *GameServiceImpl) GetUserInfo(ctx context.Context, userID string) (model.User, error) {
	return s.userService.GetUserByID(ctx, userID)
}

// Получает активные игры пользователя
func (s *GameServiceImpl) GetUserActiveGames(ctx context.Context, userID string) ([]model.Game, error) {
	return s.repo.GetUserActiveGames(ctx, userID)
}
