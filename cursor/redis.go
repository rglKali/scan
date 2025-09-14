package cursor

import (
	"context"
	_ "embed"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

//go:embed cursor.lua
var redisLuaCursorUpdate string

type redisCursor struct {
	rdb redis.UniversalClient
}

func NewRedisCursor(rdb redis.UniversalClient) Cursor {
	return &redisCursor{
		rdb: rdb,
	}
}

var _ Cursor = (*redisCursor)(nil)

func (c *redisCursor) Update(ctx context.Context, block uint64, tx uint, log uint) bool {
	updated, err := c.rdb.Eval(ctx, redisLuaCursorUpdate, []string{"bsc:cursor", "bsc:finalized"}, block, tx, log).Bool()
	if err != nil {
		logrus.WithError(err).Error("redis.Eval")
		return false
	}
	return updated
}

func (c *redisCursor) Block(ctx context.Context) uint64 {
	block, err := c.rdb.HGet(ctx, "bsc:cursor", "block").Uint64()
	if err != nil && err != redis.Nil {
		logrus.WithError(err).Error("redis.HGet")
		return 0
	}
	return block
}
