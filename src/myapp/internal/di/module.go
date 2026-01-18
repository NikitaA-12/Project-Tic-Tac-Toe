package di

import (
	"context"
	"fmt"
	"log"
	"myapp/api/handler"
	"myapp/api/middleware"
	"myapp/internal/app/serviceimpl"
	"myapp/internal/domain/repository"
	"myapp/internal/domain/service"
	"myapp/internal/infra/db"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(NewPostgresPool),
	fx.Provide(
		fx.Annotate(
			db.NewPostgresGameRepository,
			fx.As(new(repository.GameRepository)),
		),
	),
	fx.Provide(
		fx.Annotate(
			db.NewPostgresUserRepository,
			fx.As(new(repository.UserRepository)),
		),
	),
	fx.Provide(
		fx.Annotate(
			serviceimpl.NewUserService,
			fx.As(new(service.UserService)),
		),
	),
	fx.Provide(
		fx.Annotate(
			NewAuthService,
			fx.As(new(service.AuthService)),
		),
	),
	fx.Provide(
		fx.Annotate(
			serviceimpl.NewGameService,
			fx.As(new(service.GameService)),
		),
	),
	fx.Provide(handler.NewGameHandler),
	fx.Provide(handler.NewAuthHandler),
	fx.Provide(handler.NewUserHandler),
	fx.Provide(middleware.NewUserAuthenticator),
)

func NewAuthService(userService service.UserService) *serviceimpl.AuthServiceImpl {
	jwtSecret := getJWTSecret()
	return serviceimpl.NewAuthService(userService, jwtSecret)
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-for-development-only"
		log.Println("WARNING: Using default JWT secret. Set JWT_SECRET environment variable for production!")
	}
	return secret
}

func NewPostgresPool(lc fx.Lifecycle) (*pgxpool.Pool, error) {
	connString := "postgres://tictactoe_user:password123@localhost:5432/tictactoe_db?sslmode=disable"

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string: %w", err)
	}

	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute
	config.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Println("Connecting to PostgreSQL...")

			if err := pool.Ping(ctx); err != nil {
				return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
			}
			log.Println("Connected to PostgreSQL")

			gameRepo := db.NewPostgresGameRepository(pool)
			if err := gameRepo.Init(ctx); err != nil {
				return fmt.Errorf("failed to initialize games table: %w", err)
			}

			userRepo := db.NewPostgresUserRepository(pool)
			if err := userRepo.Init(ctx); err != nil {
				return fmt.Errorf("failed to initialize users table: %w", err)
			}

			log.Println("Database tables initialized")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("Closing PostgreSQL pool...")
			pool.Close()
			log.Println("Pool closed")
			return nil
		},
	})

	return pool, nil
}
