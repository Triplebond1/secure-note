package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Triplebond1/secure-notes/internal/auth"
	"github.com/Triplebond1/secure-notes/internal/config"
	"github.com/Triplebond1/secure-notes/internal/users"
	"github.com/joho/godotenv"

	"github.com/Triplebond1/secure-notes/internal/database"
)

type Note struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Method:", r.Method)
	fmt.Println("URL:", r.URL.Path)

	fmt.Fprintln(w, "Welcome to Secure Notes!")
}

func notesHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		fmt.Fprintln(w, "Fetching note")

	case http.MethodPost:
		var note Note

		fmt.Println("Before:", note)

		//r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		// decoder := json.NewDecoder(r.Body)
		// decoder.DisallowUnknownFields()

		// err := decoder.Decode(&note)
		// if err != nil {
		// 	http.Error(w, "Invalid JSON", http.StatusBadRequest)
		// 	return
		// }

		err := decodeJSON(w, r, &note)

		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		if err != nil {
			// Handle first decoding error
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		//io.EOF means End Of File

		if note.Title == "" || note.Content == "" {
			http.Error(w, "Title and content are required", http.StatusBadRequest)
			return
		}

		fmt.Println("Decode error:", err)
		fmt.Println("After", note)
		fmt.Println("Title:", note.Title)
		fmt.Println("Content:", note.Content)

		fmt.Fprintln(w, "Note created")
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return

	}

}

// func main() {
// 	http.HandleFunc("/", homeHandler)
// 	http.HandleFunc("/notes/", notesHandler)

// 	fmt.Println("Server running on :8080")

// 	err := http.ListenAndServe(":8080", nil)
// 	if err != nil {
// 		fmt.Println("Server error:", err)
// 	}
// }

// func slowHandler(w http.ResponseWriter, r *http.Request) {
// 	log.Println("Slow request started")

// 	time.Sleep(15 * time.Second)

// 	w.Write([]byte("Request completed"))
// 	log.Println("Slow request finished")
// }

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

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService, []byte(cfg.JWTSecret))

	secret := []byte(cfg.JWTSecret)

	mux := http.NewServeMux()

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/notes/", notesHandler)
	// mux.HandleFunc("POST /register", registerUser)
	mux.HandleFunc("POST /register", userHandler.Register)
	// mux.HandleFunc("POST /login", loginUser)
	mux.HandleFunc("POST /login", userHandler.Login)
	//mux.HandleFunc("/slow", slowHandler)
	mux.Handle("GET /notes", protected(secret, listNotes))
	mux.Handle("POST /notes", protected(secret, createNote))

	//handler := loggingMiddleware(authMiddleware(mux))
	handler := loggingMiddleware(mux)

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

//func main() {

// opts := &slog.HandlerOptions{
// 	Level: slog.LevelInfo,
// }

// logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

// logger.Error(
// 	"failed to retrieve note",
// 	"user_id", "user-123",
// 	"note_id", "note-456",
// 	"error", "database connection failed",
// )
// logger.Debug("debug message")
// logger.Info("info message")
// logger.Warn("warning message")
// logger.Error("error message")

// secret := os.Getenv("JWT_SECRET")
// fmt.Println(secret)

// secret, exists := os.LookupEnv("JWT_SECRET")
// fmt.Println(secret, exists)

// secret := make([]byte, 32)

// _, err := rand.Read(secret)
// if err != nil {
// 	panic(err)
// }

// fmt.Println(hex.EncodeToString(secret))

// databaseURL := "postgres://admin:password@localhost:5432/secure_notes"

// parsed, err := url.Parse(databaseURL)
// if err != nil {
// 	panic(err)
// }

// fmt.Println("Scheme:", parsed.Scheme)
// fmt.Println("Host:", parsed.Host)
// fmt.Println("Path:", parsed.Path)
// fmt.Println("Username:", parsed.User.Username())
// host := parsed.Hostname()
// port := parsed.Port()

// fmt.Println("Hostname:", host)
// fmt.Println("Port:", port)
// databaseName := strings.TrimPrefix(parsed.Path, "/")
// fmt.Println("Database:", databaseName)

// port1, err := strconv.Atoi("5432")

// fmt.Println(port1)
// fmt.Println(err)

// }
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain only one JSON value")
		}
		return err
	}

	return nil
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Incoming request:", r.Method, r.URL.Path)

		//w.Header().Set("X-App-Name", "Secure Notes")
		next.ServeHTTP(w, r)

		w.Header().Set("X-App-Name", "Secure Notes")
		fmt.Println("Request completed")
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if !strings.HasPrefix(token, "Bearer ") {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")

		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func getNote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintln(w, id)
}

func listNotes(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintln(w, id)
}

func createNote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintln(w, id)
}

func registerUser(w http.ResponseWriter, r *http.Request) {}

func loginUser(w http.ResponseWriter, r *http.Request) {

}

func protected(secret []byte, handler http.HandlerFunc) http.Handler {
	return auth.AuthMiddleware(secret, handler)
}
