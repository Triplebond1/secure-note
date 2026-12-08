package transfer

import (
	"context"
	"errors"
	"testing"
)

var ErrDatabaseFailure = errors.New("database failure")

type MockTransferRepository struct {
	Called bool
	FromID int
	ToID   int
	Amount int64
	Err    error
}

func (m *MockTransferRepository) Transfer(
	ctx context.Context,
	fromID, toID int,
	amount int64,
) error {
	m.Called = true
	m.FromID = fromID
	m.ToID = toID
	m.Amount = amount

	return m.Err
}

func TestTransferRepository(t *testing.T) {

	repo := &MockTransferRepository{}
	service := NewTransferService(repo)

	ctx := context.Background()

	err := service.Transfer(ctx, 1, 2, 100)

	if errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected invalid transfer amount, got: %v", err)
	}

	if repo.Called != true || repo.FromID != 1 || repo.ToID != 2 || repo.Amount != 100 {
		t.Fatal("expected repository not to be called")
	}
}

func TestCheckErrIsCorrectlyPassed(t *testing.T) {
	repoo := MockTransferRepository{
		Err: ErrDatabaseFailure,
	}

	service := NewTransferService(&repoo)

	ctx := context.Background()

	err := service.Transfer(ctx, 1, 2, 100)

	if !errors.Is(err, ErrDatabaseFailure) {
		t.Fatalf("expected database error: %v", err)
	}

}

func TestTransferErrorWrapping(t *testing.T) {
	repo := &MockTransferRepository{
		Err: ErrDatabaseFailure,
	}

	service := NewTransferService(repo)

	err := service.Transfer(context.Background(), 1, 2, 100)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	expected := "transfer service: database failure"

	if err.Error() != expected {
		t.Fatalf("expected %q, got %q", expected, err.Error())
	}

	if !errors.Is(err, ErrDatabaseFailure) {
		t.Fatal("expected original database error to be preserved")
	}
}
