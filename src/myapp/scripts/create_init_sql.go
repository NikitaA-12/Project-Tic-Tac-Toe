package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("Creating database initialization script...")

	dir := "docker-entrypoint-initdb.d"
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		panic(fmt.Sprintf("Failed to create directory: %v", err))
	}

	sqlContent := `CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    login VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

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
);

CREATE INDEX IF NOT EXISTS idx_games_user_id ON games (user_id);
CREATE INDEX IF NOT EXISTS idx_games_status ON games (status);
CREATE INDEX IF NOT EXISTS idx_users_login ON users (login);`

	filePath := filepath.Join(dir, "01-init-tables.sql")
	err = os.WriteFile(filePath, []byte(sqlContent), 0644)
	if err != nil {
		panic(fmt.Sprintf("Failed to write SQL file: %v", err))
	}

	info, err := os.Stat(filePath)
	if err != nil {
		panic(fmt.Sprintf("Failed to verify SQL file: %v", err))
	}

	fmt.Printf("Database initialization script created: %s (%d bytes)\n", filePath, info.Size())
}
