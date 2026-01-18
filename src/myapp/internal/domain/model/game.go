package model

import (
	"time"

	"github.com/google/uuid"
)

type GameStatus string

const (
	GameStatusWaiting  GameStatus = "waiting"
	GameStatusPlaying  GameStatus = "playing"
	GameStatusDraw     GameStatus = "draw"
	GameStatusFinished GameStatus = "finished"
)

type GameType string

const (
	GameTypeVsComputer GameType = "vs_computer"
	GameTypeVsPlayer   GameType = "vs_player"
)

type Game struct {
	ID          uuid.UUID  `db:"id"`
	UserID      uuid.UUID  `db:"user_id"`
	PlayerXID   uuid.UUID  `db:"player_x_id"`
	PlayerOID   uuid.UUID  `db:"player_o_id"`
	CurrentTurn uuid.UUID  `db:"current_turn"`
	Board       Board      `db:"board"`
	Status      GameStatus `db:"status"`
	Type        GameType   `db:"type"`
	WinnerID    uuid.UUID  `db:"winner_id"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

func NewUUID() uuid.UUID {
	return uuid.New()
}

func (g *Game) GetPlayerSymbol(playerID uuid.UUID) int {
	if playerID == g.PlayerXID {
		return PlayerX
	} else if playerID == g.PlayerOID {
		return PlayerO
	}
	return Empty
}

func (g *Game) GetPlayerID(symbol int) uuid.UUID {
	switch symbol {
	case PlayerX:
		return g.PlayerXID
	case PlayerO:
		return g.PlayerOID
	default:
		return uuid.Nil
	}
}

func (g *Game) IsPlayer(userID uuid.UUID) bool {
	return userID == g.PlayerXID || userID == g.PlayerOID
}

func (g *Game) CanMakeMove(userID uuid.UUID) bool {
	return g.Status == GameStatusPlaying &&
		g.CurrentTurn == userID &&
		g.IsPlayer(userID)
}

func (g *Game) GetOpponent(userID uuid.UUID) uuid.UUID {
	if userID == g.PlayerXID {
		return g.PlayerOID
	} else if userID == g.PlayerOID {
		return g.PlayerXID
	}
	return uuid.Nil
}
