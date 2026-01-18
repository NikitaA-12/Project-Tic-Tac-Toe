package db

import (
	"context"
	"fmt"
	"time"

	"myapp/internal/domain/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresGameRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresGameRepository(pool *pgxpool.Pool) *PostgresGameRepository {
	return &PostgresGameRepository{pool: pool}
}

func (r *PostgresGameRepository) Init(ctx context.Context) error {
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS games (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL,
			player_x_id UUID NOT NULL,
			player_o_id UUID,
			current_turn UUID,
			board JSON NOT NULL,
			status VARCHAR(20) DEFAULT 'waiting',
			type VARCHAR(20) DEFAULT 'vs_computer',
			winner_id UUID,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			CONSTRAINT fk_player_x FOREIGN KEY (player_x_id) REFERENCES users(id),
			CONSTRAINT fk_player_o FOREIGN KEY (player_o_id) REFERENCES users(id),
			CONSTRAINT fk_winner FOREIGN KEY (winner_id) REFERENCES users(id)
		)
	`

	if _, err := r.pool.Exec(ctx, createTableQuery); err != nil {
		return fmt.Errorf("failed to create games table: %w", err)
	}

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_games_user_id ON games (user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_games_status ON games (status)`,
	}

	for _, q := range indexes {
		if _, err := r.pool.Exec(ctx, q); err != nil {
			fmt.Printf("Note: could not create index: %v\n", err)
		}
	}
	return nil
}

func (r *PostgresGameRepository) Save(ctx context.Context, game model.Game) error {
	boardJSON, err := game.Board.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to convert board to JSON: %w", err)
	}

	query := `
		INSERT INTO games (id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE 
		SET 
			player_x_id = EXCLUDED.player_x_id,
			player_o_id = EXCLUDED.player_o_id,
			current_turn = EXCLUDED.current_turn,
			board = EXCLUDED.board,
			status = EXCLUDED.status,
			type = EXCLUDED.type,
			winner_id = EXCLUDED.winner_id,
			updated_at = EXCLUDED.updated_at
	`

	createdAt := game.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	updatedAt := time.Now()

	_, err = r.pool.Exec(ctx, query,
		game.ID, game.UserID, game.PlayerXID,
		uuidToNull(game.PlayerOID), uuidToNull(game.CurrentTurn),
		boardJSON, string(game.Status), string(game.Type),
		uuidToNull(game.WinnerID), createdAt, updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save game %s: %w", game.ID, err)
	}

	return nil
}

func (r *PostgresGameRepository) GetByID(ctx context.Context, id string) (model.Game, error) {
	gameUUID, err := uuid.Parse(id)
	if err != nil {
		return model.Game{}, fmt.Errorf("invalid UUID format '%s': %w", id, err)
	}

	query := `
		SELECT id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at 
		FROM games WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, gameUUID)
	return r.scanGameRow(row)
}

func (r *PostgresGameRepository) GetByUserID(ctx context.Context, userID string) ([]model.Game, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid UUID format '%s': %w", userID, err)
	}

	// Ищем игры где пользователь является участником (player_x_id ИЛИ player_o_id)
	query := `
        SELECT id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at 
        FROM games WHERE player_x_id = $1 OR player_o_id = $1 
        ORDER BY created_at DESC
    `

	rows, err := r.pool.Query(ctx, query, userUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user games: %w", err)
	}
	defer rows.Close()

	return r.scanGames(rows)
}

func (r *PostgresGameRepository) GetWaitingGames(ctx context.Context) ([]model.Game, error) {
	query := `
		SELECT id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at 
		FROM games WHERE status = 'waiting' AND type = 'vs_player' ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query waiting games: %w", err)
	}
	defer rows.Close()

	return r.scanGames(rows)
}

func (r *PostgresGameRepository) GetUserActiveGames(ctx context.Context, userID string) ([]model.Game, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid UUID format '%s': %w", userID, err)
	}

	query := `
		SELECT id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at 
		FROM games WHERE (player_x_id = $1 OR player_o_id = $1) AND status IN ('waiting', 'playing') ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active games: %w", err)
	}
	defer rows.Close()

	return r.scanGames(rows)
}

func (r *PostgresGameRepository) GetAll(ctx context.Context) ([]model.Game, error) {
	query := `
		SELECT id, user_id, player_x_id, player_o_id, current_turn, board, status, type, winner_id, created_at, updated_at 
		FROM games ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all games: %w", err)
	}
	defer rows.Close()

	return r.scanGames(rows)
}

func (r *PostgresGameRepository) Delete(ctx context.Context, id string) error {
	gameUUID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid UUID format '%s': %w", id, err)
	}

	query := `DELETE FROM games WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, gameUUID)
	if err != nil {
		return fmt.Errorf("failed to delete game %s: %w", id, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("game %s not found", id)
	}

	return nil
}

func (r *PostgresGameRepository) Exists(ctx context.Context, id string) (bool, error) {
	gameUUID, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid UUID format '%s': %w", id, err)
	}

	query := `SELECT EXISTS(SELECT 1 FROM games WHERE id = $1)`
	var exists bool
	err = r.pool.QueryRow(ctx, query, gameUUID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}

	return exists, nil
}

func (r *PostgresGameRepository) scanGames(rows pgx.Rows) ([]model.Game, error) {
	var games []model.Game

	for rows.Next() {
		game, err := r.scanGameRow(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan game row: %w", err)
		}
		games = append(games, game)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return games, nil
}

func (r *PostgresGameRepository) scanGameRow(row pgx.Row) (model.Game, error) {
	var game model.Game
	var boardJSON string
	var createdAt, updatedAt time.Time
	var playerOID, currentTurn, winnerID *uuid.UUID

	err := row.Scan(
		&game.ID, &game.UserID, &game.PlayerXID, &playerOID, &currentTurn,
		&boardJSON, &game.Status, &game.Type, &winnerID, &createdAt, &updatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.Game{}, fmt.Errorf("game not found")
		}
		return model.Game{}, fmt.Errorf("failed to scan row: %w", err)
	}

	game.PlayerOID = uuidFromPtr(playerOID)
	game.CurrentTurn = uuidFromPtr(currentTurn)
	game.WinnerID = uuidFromPtr(winnerID)

	game.Board, err = model.BoardFromJSON(boardJSON)
	if err != nil {
		return model.Game{}, fmt.Errorf("failed to parse board JSON: %w", err)
	}

	game.CreatedAt = createdAt
	game.UpdatedAt = updatedAt

	return game, nil
}

func uuidFromPtr(ptr *uuid.UUID) uuid.UUID {
	if ptr != nil {
		return *ptr
	}
	return uuid.Nil
}

func uuidToNull(id uuid.UUID) interface{} {
	if id == uuid.Nil {
		return nil
	}
	return id
}
