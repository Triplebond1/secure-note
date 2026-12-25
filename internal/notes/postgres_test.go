package notes

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Triplebond1/secure-notes/internal/auth"
	"github.com/Triplebond1/secure-notes/internal/config"
	"github.com/Triplebond1/secure-notes/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func setupTestRepository(t *testing.T) (*pgxpool.Pool, int64, context.Context, context.CancelFunc) {
	t.Helper()

	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseUrlTest)
	if err != nil {
		t.Fatalf("unable to connect to database: %v", err)
	}

	// _, err = pool.Exec(
	// 	ctx,
	// 	`DELETE FROM users WHERE email = $1`,
	// 	"note-integration-test1@example.com",
	// )

	// if err != nil {
	// 	t.Fatalf("unable to delete user %s", err)
	// }

	// _, err = pool.Exec(
	// 	ctx,
	// 	`DELETE FROM users WHERE email = $1`,
	// 	"note-integration-test@example.com",
	// )

	// if err != nil {
	// 	t.Fatalf("unable to delete user %s", err)
	// }

	password := "password123"

	passwordHash, err := auth.HashPassword(password)

	if err != nil {
		t.Fatal(err)
	}

	var userID int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
	 VALUES ($1, $2)
	 RETURNING id`,
		"note-integration-test@example.com",
		passwordHash,
	).Scan(&userID)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return pool, userID, ctx, cancel
}

func TestGetAllNotesIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	var note1 Note
	var note2 Note
	var title = "knoffjfoejfiofje"
	var content = "ldjkjdhvisdjfkdp'a"

	err := pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note1.ID,
		&note1.UserID,
		&note1.Title,
		&note1.Content,
		&note1.CreatedAt,
		&note1.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	err = pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note2.ID,
		&note2.UserID,
		&note2.Title,
		&note2.Content,
		&note2.CreatedAt,
		&note2.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	note, err := repo.GetAllNotes(ctx, userID)

	if err != nil {
		t.Fatalf("unable to get all notes: %v", err)
	}

	if len(note) != 2 {
		t.Fatalf("note should be 2: %v", len(note))
	}

	if note1.UserID != userID {
		t.Fatalf("note user_id should be %d: %v", userID, len(note))
	}

	if note2.UserID != userID {
		t.Fatalf("note user_id should be %d: %v", userID, len(note))
	}

	if note1.Content != content {
		t.Fatalf("note content should be %s: %v", content, len(note))
	}

	if note2.Content != content {
		t.Fatalf("note content should be %s: %v", content, len(note))
	}

	if note1.Title != title {
		t.Fatalf("note title should be %s: %v", title, len(note))
	}

	if note2.Title != title {
		t.Fatalf("note title should be %s: %v", title, len(note))
	}
}

func TestGetAllNotesUserIsolationIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	var userID2 int64

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		_, err = pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID2,
		)

		if err != nil {
			t.Errorf("failed to clean up test user2: %v", err)
		}
		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	var note1 Note
	var note2 Note
	var note3 Note
	var title = "knoffjfoejfiofje"
	var content = "ldjkjdhvisdjfkdp'a"

	err := pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note1.ID,
		&note1.UserID,
		&note1.Title,
		&note1.Content,
		&note1.CreatedAt,
		&note1.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	err = pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID, title, content).Scan(
		&note2.ID,
		&note2.UserID,
		&note2.Title,
		&note2.Content,
		&note2.CreatedAt,
		&note2.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	password := "password123"

	passwordHash, err := auth.HashPassword(password)

	if err != nil {
		t.Fatal(err)
	}

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
	 VALUES ($1, $2)
	 RETURNING id`,
		"note-integration-test1@example.com",
		passwordHash,
	).Scan(&userID2)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	err = pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, content, created_at, updated_at;`,
		userID2, title, content).Scan(
		&note3.ID,
		&note3.UserID,
		&note3.Title,
		&note3.Content,
		&note3.CreatedAt,
		&note3.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	note, err := repo.GetAllNotes(ctx, userID)

	if err != nil {
		t.Fatalf("unable to get all notes: %v", err)
	}

	if len(note) != 2 {
		t.Fatalf("note should be 2: %v", len(note))
	}

	if note1.Content != content {
		t.Fatalf("note content should be %s: %v", content, len(note))
	}

	if note2.Content != content {
		t.Fatalf("note content should be %s: %v", content, len(note))
	}

	if note1.Title != title {
		t.Fatalf("note title should be %s: %v", title, len(note))
	}

	if note2.Title != title {
		t.Fatalf("note title should be %s: %v", title, len(note))
	}
}

func TestCreateNoteIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	var title = "A title"
	var content = "some content"

	note, err := repo.CreateNote(ctx, userID, title, content)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	if note.ID <= 0 {
		t.Fatalf("note ID should be greater than 0: %v", err)
	}

	if note.Content != content {
		t.Fatalf("note content should be %s", content)
	}

	if note.Title != title {
		t.Fatalf("note title should be %s", title)
	}

	if note.UserID != userID {
		t.Fatalf("note userID should be %d", userID)
	}

	if note.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be populated")
	}

	if note.UpdatedAt.IsZero() {
		t.Fatal("expected UpdatedAt to be populated")
	}

	if note.UpdatedAt.Before(note.CreatedAt) {
		t.Fatal("UpdatedAt should not be before CreatedAt")
	}
}

func TestDeleteNoteIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	var title = "A title"
	var content = "some content"

	note, err := repo.CreateNote(ctx, userID, title, content)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	err = repo.DeleteNote(ctx, note.ID, userID)

	if err != nil {
		t.Fatalf("unable to delete note: %v", err)
	}

	_, err = repo.GetNoteByID(ctx, note.ID, userID)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("note should note exist again: %v", err)
	}

}

func TestDeleteNoteByAnotherUserIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	password := "password123"

	passwordHash, err := auth.HashPassword(password)

	if err != nil {
		t.Fatal(err)
	}

	var userID2 int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
	 VALUES ($1, $2)
	 RETURNING id`,
		"note-integration-test4@example.com",
		passwordHash,
	).Scan(&userID2)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		_, err = pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID2,
		)

		if err != nil {
			t.Errorf("failed to clean up test user2: %v", err)
		}

		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	var title = "A title"
	var content = "some content"

	note, err := repo.CreateNote(ctx, userID, title, content)

	if err != nil {
		t.Fatalf("unable to create note: %v", err)
	}

	err = repo.DeleteNote(ctx, note.ID, userID2)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("note should note exist again for user2: %v", err)
	}

	_, err = repo.GetNoteByID(ctx, note.ID, userID)

	if err != nil {
		t.Fatalf("note should exist for user1: %v", err)
	}

}

func TestDeleteNoteThatDoesNotExistIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)

		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()

		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	err := repo.DeleteNote(ctx, 99999999999999999, userID)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("note should note exist: %v", err)
	}

}

func TestUpdateNoteIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()
		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	note, err := repo.CreateNote(
		ctx,
		userID,
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	updatedNote, err := repo.UpdateNote(
		ctx,
		note.ID,
		userID,
		"Updated title",
		"Updated content",
	)
	if err != nil {
		t.Fatalf("failed to update note: %v", err)
	}

	if updatedNote.Title != "Updated title" {
		t.Errorf("expected updated title, got %q", updatedNote.Title)
	}

	if updatedNote.Content != "Updated content" {
		t.Errorf("expected updated content, got %q", updatedNote.Content)
	}

	if !updatedNote.UpdatedAt.After(note.UpdatedAt) {
		t.Errorf(
			"expected updated_at to change: before=%v after=%v",
			note.UpdatedAt,
			updatedNote.UpdatedAt,
		)
	}
}

func TestUpdateNoteByAnotherUserIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	passwordHash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}

	var userID2 int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
		 VALUES ($1, $2)
		 RETURNING id`,
		fmt.Sprintf("note-update-%d@example.com", time.Now().UnixNano()),
		passwordHash,
	).Scan(&userID2)

	if err != nil {
		t.Fatalf("failed to create second user: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(cleanupCtx,
			`DELETE FROM users WHERE id = $1`, userID)
		if err != nil {
			t.Errorf("failed to clean up first user: %v", err)
		}

		_, err = pool.Exec(cleanupCtx,
			`DELETE FROM users WHERE id = $1`, userID2)
		if err != nil {
			t.Errorf("failed to clean up second user: %v", err)
		}

		cancel()
		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	note, err := repo.CreateNote(
		ctx,
		userID,
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	_, err = repo.UpdateNote(
		ctx,
		note.ID,
		userID2,
		"Hacked title",
		"Hacked content",
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}

	originalNote, err := repo.GetNoteByID(ctx, note.ID, userID)
	if err != nil {
		t.Fatalf("failed to retrieve original note: %v", err)
	}

	if originalNote.Title != "Original title" {
		t.Errorf("note title was unexpectedly changed: %q", originalNote.Title)
	}

	if originalNote.Content != "Original content" {
		t.Errorf("note content was unexpectedly changed: %q", originalNote.Content)
	}
}

func TestUpdateNoteThatDoesNotExistIntegration(t *testing.T) {
	pool, userID, ctx, cancel := setupTestRepository(t)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		cancel()
		pool.Close()
	})

	repo := NewPostgresNoteRepository(pool)

	_, err := repo.UpdateNote(
		ctx,
		999999999,
		userID,
		"Updated title",
		"Updated content",
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

//go test ./internal/notes -run TestCreateNoteIntegration -v
