package di

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"myapp/api/handler"
	"myapp/api/middleware"

	"go.uber.org/fx"
)

func Run() {
	app := fx.New(
		Module,

		fx.Invoke(func(lc fx.Lifecycle,
			gameHandler *handler.GameHandler,
			authHandler *handler.AuthHandler,
			userHandler *handler.UserHandler,
			authenticator *middleware.UserAuthenticator) {

			mux := http.NewServeMux()

			mux.Handle("/auth/", authHandler)
			mux.Handle("/game", gameHandler)
			mux.Handle("/game/", gameHandler)
			mux.Handle("/games/available", gameHandler)
			mux.Handle("/user/", userHandler)

			protectedHandler := authenticator.Middleware(mux)

			server := &http.Server{
				Addr:    ":8080",
				Handler: protectedHandler,
			}

			lc.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					go func() {
						log.Println("Server started on http://localhost:8080")
						log.Println("Authentication endpoints:")
						log.Println("POST /auth/signup - User registration")
						log.Println("POST /auth/signin - User login (JWT token)")
						log.Println("Game endpoints (require authentication):")
						log.Println("POST /game - Create new game (vs_computer or vs_player)")
						log.Println("GET  /game - Get user's games")
						log.Println("GET  /games/available - Get available games to join")
						log.Println("POST /game/{id}/join - Join game")
						log.Println("POST /game/{id}/move - Make a move")
						log.Println("GET  /game/{id} - Get game info")
						log.Println("User endpoints:")
						log.Println("GET  /user/{id} - Get user info by ID")
						log.Println("")
						log.Println("Example usage:")
						log.Println("1. Register user: POST /auth/signup")
						log.Println("2. Login: POST /auth/signin")
						log.Println("3. Create game: POST /game with {\"type\": \"vs_computer\"}")
						log.Println("4. Make move: POST /game/{id}/move with {\"row\": 0, \"col\": 0}")

						if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
							log.Fatalf("ListenAndServe error: %v", err)
						}
					}()
					return nil
				},
				OnStop: func(ctx context.Context) error {
					log.Println("Stopping HTTP server...")

					shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()

					return server.Shutdown(shutdownCtx)
				},
			})
		}),
	)

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Println("Starting Tic-Tac-Toe server with authentication...")
		log.Println("Press Ctrl+C to stop the server gracefully")
		app.Run()
	}()

	sig := <-stopChan
	log.Printf("Received signal: %v", sig)
	log.Println("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := app.Stop(ctx); err != nil {
		log.Fatalf("Failed to stop application: %v", err)
	}

	log.Println("Application stopped successfully")
}
