package cursor

import "context"

type memoryCursor struct {
	block uint64
	tx    uint
	log   uint
}

var _ Cursor = (*memoryCursor)(nil)

func NewMemoryCursor(block uint64) Cursor {
	return &memoryCursor{
		block: block,
		tx:    0,
		log:   0,
	}
}

func (c *memoryCursor) Update(ctx context.Context, block uint64, tx uint, log uint) bool {
	if c.block > block {
		return false
	}
	if c.block < block {
		c.block = block
		c.tx = tx
		c.log = log
		return true
	}
	if c.tx > tx {
		return false
	}
	if c.tx < tx {
		c.tx = tx
		c.log = log
		return true
	}
	if c.log > log {
		return false
	}
	if c.log < log {
		c.log = log
		return true
	}
	c.log = log
	return false // same log
}

func (c *memoryCursor) Block(ctx context.Context) uint64 {
	return c.block
}
