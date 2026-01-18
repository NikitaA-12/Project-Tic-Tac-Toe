package serviceimpl

import (
	"context"
	"fmt"
	"myapp/internal/domain/model"
	"myapp/internal/domain/repository"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceImpl struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserServiceImpl {
	return &UserServiceImpl{repo: repo}
}

func (s *UserServiceImpl) Register(ctx context.Context, login, password string) (string, error) {
	// Валидация логина и пароля
	if err := s.ValidateCredentials(login, password); err != nil {
		return "", err
	}

	// Проверяем, существует ли пользователь
	exists, err := s.repo.Exists(ctx, login)
	if err != nil {
		return "", fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return "", fmt.Errorf("user with login %s already exists", login)
	}

	// Хешируем пароль
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	// Создаем пользователя
	user := model.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Сохраняем пользователя
	if err := s.repo.Save(ctx, user); err != nil {
		return "", fmt.Errorf("failed to save user: %w", err)
	}

	return user.ID.String(), nil
}

func (s *UserServiceImpl) Authenticate(ctx context.Context, login, password string) (string, error) {
	// Получаем пользователя по логину
	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	// Проверяем пароль
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	return user.ID.String(), nil
}

func (s *UserServiceImpl) GetUserByID(ctx context.Context, userID string) (model.User, error) {
	return s.repo.GetByID(ctx, userID)
}

func (s *UserServiceImpl) ValidateCredentials(login, password string) error {
	// Валидация логина
	if login == "" {
		return fmt.Errorf("login cannot be empty")
	}
	if utf8.RuneCountInString(login) < 3 {
		return fmt.Errorf("login must be at least 3 characters long")
	}
	if utf8.RuneCountInString(login) > 50 {
		return fmt.Errorf("login must be at most 50 characters long")
	}

	// Валидация пароля
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}
	if utf8.RuneCountInString(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters long")
	}

	return nil
}
