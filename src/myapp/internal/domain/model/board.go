package model

import (
	"encoding/json"
	"fmt"
)

const BoardSize = 3

type Board [BoardSize][BoardSize]int

const (
	Empty   = 0 // пустая клетка
	PlayerX = 1 // игрок X (крестики)
	PlayerO = 2 // игрок O (нолики)
)

// Проверяет, что новое поле отличается от предыдущего ровно одним ходом
func ValidateBoard(newBoard, previousBoard Board) bool {
	changesCount := 0

	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			oldCell := previousBoard[row][col]
			newCell := newBoard[row][col]

			if oldCell != newCell {
				changesCount++

				// Ход должен быть сделан в пустую клетку
				if oldCell != Empty {
					return false
				}
				// Новый символ должен быть либо PlayerX, либо PlayerO
				if newCell != PlayerX && newCell != PlayerO {
					return false
				}
			}
		}
	}

	// Должен быть ровно один ход
	return changesCount == 1
}

// Проверяет, закончилась ли игра и кто победил
// Возвращает:
// - over = true, если игра завершена (победа или ничья)
// - winner = PlayerX или PlayerO, если кто-то выиграл; 0 — ничья
func IsGameOver(board Board) (over bool, winner int) {
	// Проверка строк и столбцов
	for i := 0; i < BoardSize; i++ {
		if board[i][0] != Empty && board[i][0] == board[i][1] && board[i][1] == board[i][2] {
			return true, board[i][0]
		}
		if board[0][i] != Empty && board[0][i] == board[1][i] && board[1][i] == board[2][i] {
			return true, board[0][i]
		}
	}

	// Проверка диагоналей
	if board[0][0] != Empty && board[0][0] == board[1][1] && board[1][1] == board[2][2] {
		return true, board[0][0]
	}
	if board[0][2] != Empty && board[0][2] == board[1][1] && board[1][1] == board[2][0] {
		return true, board[0][2]
	}

	// Проверка на ничью: если все клетки заполнены
	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			if board[row][col] == Empty {
				return false, 0 // Игра не окончена, есть пустые клетки
			}
		}
	}

	return true, 0 // Ничья
}

// ToJSON преобразует Board в JSON строку
func (b Board) ToJSON() (string, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return "", fmt.Errorf("failed to marshal board: %w", err)
	}
	return string(data), nil
}

// BoardFromJSON создает Board из JSON строки
func BoardFromJSON(jsonStr string) (Board, error) {
	var board Board
	err := json.Unmarshal([]byte(jsonStr), &board)
	if err != nil {
		return Board{}, fmt.Errorf("failed to unmarshal board: %w", err)
	}
	return board, nil
}
