package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Triplebond1/secure-notes/internal/auth"
	"github.com/Triplebond1/secure-notes/internal/config"
	logger "github.com/Triplebond1/secure-notes/internal/loggger"
	"github.com/Triplebond1/secure-notes/internal/notes"
	"github.com/Triplebond1/secure-notes/internal/users"
	"github.com/joho/godotenv"

	"github.com/Triplebond1/secure-notes/internal/database"
)

type userServiceAdapter struct {
	service *users.Service
}

func (a *userServiceAdapter) Login(
	ctx context.Context,
	email string,
	password string,
) (*auth.AuthenticatedUser, error) {
	user, err := a.service.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}

	return &auth.AuthenticatedUser{
		ID: user.ID,
	}, nil
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	dbCtx, dbCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer dbCancel()

	pool, err := database.NewPostgresPool(dbCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}
	defer pool.Close()

	secret := []byte(cfg.JWTSecret)
	logger := logger.New()

	//repositories
	userRepo := users.NewPostgresRepository(pool)
	refreshRepo := auth.NewPostgresRefreshTokenRepository(pool)
	noteRepo := notes.NewPostgresNoteRepository(pool)

	//services
	userService := users.NewService(userRepo)
	refreshService := auth.NewRefreshService(refreshRepo, secret)
	noteService := notes.NewNoteService(noteRepo, logger)

	//handlers
	userHandler := users.NewHandler(userService, secret)
	refreshHandler := auth.NewRefreshHandler(refreshService)
	noteHandler := notes.NewNoteHandler(noteService)

	userAdapter := &userServiceAdapter{
		service: userService,
	}

	authService := auth.NewAuthService(
		userAdapter,
		refreshService,
		secret,
	)

	authHandler := auth.NewAuthHandler(authService)

	mux := http.NewServeMux()

	/////////////////
	//AUTH
	////////////////

	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)

	///////////////////
	//NOTE PATH
	//////////////////

	mux.Handle("GET /notes", protected(secret, http.HandlerFunc(noteHandler.GetAllNotes)))
	mux.Handle("POST /notes", protected(secret, http.HandlerFunc(noteHandler.CreateNote)))
	mux.Handle("POST /notes/idempotent", protected(secret, http.HandlerFunc(noteHandler.CreateNoteIdempotent)))

	mux.Handle("GET /notes/{id}", protected(secret, http.HandlerFunc(noteHandler.GetNoteByID)))
	mux.Handle("PUT /notes/{id}", protected(secret, http.HandlerFunc(noteHandler.UpdateNote)))
	mux.Handle("DELETE /notes/{id}", protected(secret, http.HandlerFunc(noteHandler.DeleteNote)))

	mux.HandleFunc("POST /refresh", refreshHandler.Refresh)

	handler := mux

	addr := ":" + cfg.Port
	fmt.Println("Server running on port", addr)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	// 1. Listen for termination signals.
	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 2. Start the HTTP server independently.
	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	// 3. Wait for either a shutdown signal or a server error.
	select {
	case <-shutdownCtx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed: %v", err)
		}
		return
	}

	// 4. Give active requests 10 seconds to finish.
	shutdownDeadlineCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	// 5. Attempt graceful shutdown.
	if err := server.Shutdown(shutdownDeadlineCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		// 6. Force-close connections if graceful shutdown fails.
		if err := server.Close(); err != nil {
			log.Printf("Forced shutdown failed: %v", err)
		}
	}

	// 7. Collect the result from ListenAndServe.
	if err := <-serverErr; err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Printf("HTTP server error: %v", err)
	}

	log.Println("Server stopped")
}

func protected(secret []byte, handler http.HandlerFunc) http.Handler {
	return auth.AuthMiddleware(secret, handler)
}
