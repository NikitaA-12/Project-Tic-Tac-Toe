package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"myapp/api/request"
	"myapp/api/response"
	"myapp/internal/domain/model"
	"myapp/internal/domain/service"

	"github.com/google/uuid"
)

type GameHandler struct {
	service service.GameService
}

func NewGameHandler(s service.GameService) *GameHandler {
	return &GameHandler{service: s}
}

func (h *GameHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Получаем userID из контекста (установленного middleware)
	userID, ok := ctx.Value("userID").(string)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	path := r.URL.Path

	switch r.Method {
	case http.MethodPost:
		if path == "/game" {
			h.handleCreateGame(w, r, userID)
		} else if strings.HasPrefix(path, "/game/") && strings.HasSuffix(path, "/join") {
			h.handleJoinGame(w, r, userID)
		} else if strings.HasPrefix(path, "/game/") && strings.HasSuffix(path, "/move") {
			h.handleMakeMove(w, r, userID)
		} else {
			h.writeError(w, "Not found", http.StatusNotFound)
		}
	case http.MethodGet:
		if path == "/game" {
			h.handleGetUserGames(w, r, userID)
		} else if path == "/games/available" {
			h.handleGetAvailableGames(w, r, userID)
		} else if strings.HasPrefix(path, "/game/") {
			h.handleGetGame(w, r, userID)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Извлекает ID игры из URL
func (h *GameHandler) extractGameID(path string) (string, error) {
	pathParts := strings.Split(path, "/")
	if len(pathParts) < 3 {
		return "", fmt.Errorf("invalid URL format")
	}

	gameID := pathParts[2]
	if _, err := uuid.Parse(gameID); err != nil {
		return "", fmt.Errorf("invalid game ID format")
	}

	return gameID, nil
}

// Создать новую игру
func (h *GameHandler) handleCreateGame(w http.ResponseWriter, r *http.Request, userID string) {
	var req request.CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	game, err := h.service.CreateGame(r.Context(), userID, req.Type)
	if err != nil {
		h.writeError(w, fmt.Sprintf("Failed to create game: %v", err), http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, h.gameToResponse(game), http.StatusCreated)
}

// Присоединиться к игре
func (h *GameHandler) handleJoinGame(w http.ResponseWriter, r *http.Request, userID string) {
	gameID, err := h.extractGameID(r.URL.Path)
	if err != nil {
		h.writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err := h.service.JoinGame(r.Context(), gameID, userID)
	if err != nil {
		h.writeError(w, fmt.Sprintf("Failed to join game: %v", err), http.StatusBadRequest)
		return
	}

	h.writeJSON(w, h.gameToResponse(game), http.StatusOK)
}

// Сделать ход
func (h *GameHandler) handleMakeMove(w http.ResponseWriter, r *http.Request, userID string) {
	gameID, err := h.extractGameID(r.URL.Path)
	if err != nil {
		h.writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req request.MakeMoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	game, err := h.service.MakeMove(r.Context(), gameID, userID, req.Row, req.Col)
	if err != nil {
		h.writeError(w, fmt.Sprintf("Failed to make move: %v", err), http.StatusBadRequest)
		return
	}

	h.writeJSON(w, h.gameToResponse(game), http.StatusOK)
}

// Получить информацию об игре
func (h *GameHandler) handleGetGame(w http.ResponseWriter, r *http.Request, userID string) {
	gameID, err := h.extractGameID(r.URL.Path)
	if err != nil {
		h.writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err := h.service.GetGame(r.Context(), gameID)
	if err != nil {
		h.writeError(w, "Game not found", http.StatusNotFound)
		return
	}

	// Проверяем, что пользователь имеет доступ к игре
	userUUID, _ := uuid.Parse(userID)
	if !game.IsPlayer(userUUID) {
		h.writeError(w, "Access denied", http.StatusForbidden)
		return
	}

	h.writeJSON(w, h.gameToResponse(game), http.StatusOK)
}

// Получить доступные игры
func (h *GameHandler) handleGetAvailableGames(w http.ResponseWriter, r *http.Request, userID string) {
	games, err := h.service.GetAvailableGames(r.Context())
	if err != nil {
		h.writeError(w, fmt.Sprintf("Failed to get available games: %v", err), http.StatusInternalServerError)
		return
	}

	var gamesResponse []response.GameInfoResponse
	for _, game := range games {
		gamesResponse = append(gamesResponse, h.gameToResponse(game))
	}

	h.writeJSON(w, gamesResponse, http.StatusOK)
}

// Получить список игр пользователя
func (h *GameHandler) handleGetUserGames(w http.ResponseWriter, r *http.Request, userID string) {
	games, err := h.service.GetUserGames(r.Context(), userID)
	if err != nil {
		h.writeError(w, fmt.Sprintf("Failed to get games: %v", err), http.StatusInternalServerError)
		return
	}

	var gamesResponse []response.GameInfoResponse
	for _, game := range games {
		gamesResponse = append(gamesResponse, h.gameToResponse(game))
	}

	h.writeJSON(w, gamesResponse, http.StatusOK)
}

// Преобразует доменную модель игры в ответ API
func (h *GameHandler) gameToResponse(game model.Game) response.GameInfoResponse {
	return response.GameInfoResponse{
		ID:          game.ID.String(),
		PlayerXID:   game.PlayerXID.String(),
		PlayerOID:   game.PlayerOID.String(),
		CurrentTurn: game.CurrentTurn.String(),
		Board:       h.convertBoardToResponse(game.Board),
		Status:      string(game.Status),
		Type:        string(game.Type),
		WinnerID:    game.WinnerID.String(),
		CreatedAt:   game.CreatedAt,
		UpdatedAt:   game.UpdatedAt,
	}
}

// Преобразует доменную доску в формат ответа
func (h *GameHandler) convertBoardToResponse(board model.Board) [][]int {
	respBoard := make([][]int, model.BoardSize)
	for i := 0; i < model.BoardSize; i++ {
		respBoard[i] = make([]int, model.BoardSize)
		for j := 0; j < model.BoardSize; j++ {
			respBoard[i][j] = board[i][j]
		}
	}
	return respBoard
}

// Записывает JSON ответ
func (h *GameHandler) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// Записывает ошибку в формате JSON
func (h *GameHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	errorResponse := map[string]interface{}{
		"error":   http.StatusText(statusCode),
		"message": message,
		"code":    statusCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse)
}
