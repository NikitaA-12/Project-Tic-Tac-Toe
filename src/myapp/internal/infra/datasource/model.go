package datasource

import (
	"myapp/internal/domain/model"

	"github.com/google/uuid"
)

// Модель для хранения игры в хранилище
type GameEntity struct {
	ID    string
	Board model.Board
}

// Маппер из domain -> datasource
func ToEntity(domainGame model.Game) GameEntity {
	return GameEntity{
		ID:    domainGame.ID.String(), // конвертация uuid.UUID в string
		Board: domainGame.Board,
	}
}

// Маппер из datasource -> domain
func ToDomain(entity GameEntity) model.Game {
	id, err := uuid.Parse(entity.ID) // конвертация string в uuid.UUID
	if err != nil {
		id = uuid.Nil
	}

	return model.Game{
		ID:    id,
		Board: entity.Board,
	}
}
