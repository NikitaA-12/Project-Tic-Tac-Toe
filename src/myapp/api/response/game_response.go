package response

import (
	"myapp/internal/domain/model"
	"time"
)

type GameResponse struct {
	Board    [][]int `json:"board"`
	GameOver bool    `json:"game_over"`
	Winner   string  `json:"winner,omitempty"` // "player", "computer", "no_winner"
}

func FromDomainBoard(board model.Board, gameOver bool, winner int) GameResponse {
	resp := GameResponse{
		Board:    make([][]int, model.BoardSize),
		GameOver: gameOver,
	}

	for i := 0; i < model.BoardSize; i++ {
		resp.Board[i] = make([]int, model.BoardSize)
		for j := 0; j < model.BoardSize; j++ {
			resp.Board[i][j] = board[i][j]
		}
	}

	// Определяем победителя
	switch winner {
	case model.PlayerX:
		resp.Winner = "player"
	case model.PlayerO:
		resp.Winner = "computer"
	case 0:
		if gameOver {
			resp.Winner = "no_winner"
		}
	}

	return resp
}

// Структуры для многопользовательской игры
type GameInfoResponse struct {
	ID          string    `json:"id"`
	PlayerXID   string    `json:"player_x_id"`
	PlayerOID   string    `json:"player_o_id"`
	CurrentTurn string    `json:"current_turn"`
	Board       [][]int   `json:"board"`
	Status      string    `json:"status"` // "waiting", "playing", "draw", "finished"
	Type        string    `json:"type"`   // "vs_computer", "vs_player"
	WinnerID    string    `json:"winner_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type UserInfoResponse struct {
	ID        string    `json:"id"`
	Login     string    `json:"login"`
	CreatedAt time.Time `json:"created_at"`
}
