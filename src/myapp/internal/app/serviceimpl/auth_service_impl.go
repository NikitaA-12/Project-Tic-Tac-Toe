package serviceimpl

import (
	"context"
	"fmt"
	"time"

	"myapp/internal/domain/service"

	"github.com/golang-jwt/jwt/v5"
)

type AuthServiceImpl struct {
	userService service.UserService
	jwtSecret   string
}

// Создает сервис авторизации с JWT
func NewAuthService(userService service.UserService, jwtSecret string) *AuthServiceImpl {
	return &AuthServiceImpl{
		userService: userService,
		jwtSecret:   jwtSecret,
	}
}

// Кастомные поля для JWT токена
type CustomClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func (s *AuthServiceImpl) SignUp(ctx context.Context, login, password string) (bool, error) {
	_, err := s.userService.Register(ctx, login, password)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *AuthServiceImpl) SignIn(ctx context.Context, login, password string) (string, string, error) {
	// 1. Аутентифицируем пользователя
	userID, err := s.userService.Authenticate(ctx, login, password)
	if err != nil {
		return "", "", fmt.Errorf("invalid credentials")
	}

	// 2. Создаем JWT токен
	token, err := s.createJWTToken(userID)
	if err != nil {
		return "", "", fmt.Errorf("failed to create token: %w", err)
	}

	// 3. Возвращаем И userID И token
	return userID, token, nil
}

func (s *AuthServiceImpl) ValidateToken(ctx context.Context, tokenString string) (string, error) {
	// 1. Парсим и проверяем JWT токен
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверяем алгоритм подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	// 2. Извлекаем claims (данные из токена)
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		_, err := s.userService.GetUserByID(ctx, claims.UserID)
		if err != nil {
			return "", fmt.Errorf("user not found")
		}

		return claims.UserID, nil
	}

	return "", fmt.Errorf("invalid token claims")
}

// Создает новый JWT токен
func (s *AuthServiceImpl) createJWTToken(userID string) (string, error) {
	// Время жизни токена - 24 часа
	expirationTime := time.Now().Add(24 * time.Hour)

	// Создаем claims (данные которые будут в токене)
	claims := &CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "tictactoe-app",
			Subject:   userID,
		},
	}

	// Создаем токен с claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен секретным ключом
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Обновляет JWT токен
func (s *AuthServiceImpl) RefreshToken(ctx context.Context, oldToken string) (string, error) {
	// Сначала проверяем старый токен
	userID, err := s.ValidateToken(ctx, oldToken)
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	// Создаем новый токен
	return s.createJWTToken(userID)
}
