package transfer

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("amount must be greater than zero")

type TransferService struct {
	repo TransferRepository
}

func NewTransferService(repo TransferRepository) *TransferService {
	return &TransferService{
		repo: repo,
	}
}

func (s *TransferService) Transfer(
	ctx context.Context,
	fromID, toID int,
	amount int64,
) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	err := s.repo.Transfer(ctx, fromID, toID, amount)
	if err != nil {
		return fmt.Errorf("transfer service: %w", err)
	}

	return nil
}
