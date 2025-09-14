package cursor

import (
	"context"
)

type Cursor interface {
	Block(ctx context.Context) uint64
	Update(ctx context.Context, block uint64, txindex uint, logindex uint) bool
}
