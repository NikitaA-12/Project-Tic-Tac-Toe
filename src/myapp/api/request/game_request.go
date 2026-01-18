package request

import (
	"myapp/internal/domain/model"
)

type GameRequest struct {
	Board [][]int `json:"board"`
}

func (r *GameRequest) ToDomainBoard() model.Board {
	var board model.Board
	for i := 0; i < model.BoardSize; i++ {
		for j := 0; j < model.BoardSize; j++ {
			board[i][j] = r.Board[i][j]
		}
	}
	return board
}

// Структуры для многопользовательской игры
type CreateGameRequest struct {
	Type model.GameType `json:"type"` // "vs_computer" или "vs_player"
}

type MakeMoveRequest struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type JoinGameRequest struct {
	GameID string `json:"game_id"`
}
