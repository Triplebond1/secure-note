package transfer

import "context"

type TransferRepository interface {
	Transfer(
		ctx context.Context,
		fromID, toID int,
		amount int64,
	) error
}
