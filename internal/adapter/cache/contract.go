package cache

import (
	"context"
	"github.com/go-redis/redis/v8"
	"time"
)

type ICache interface {
	Init()
	C() *redis.Client
	Stop(ctx context.Context)
	Store(key string, data interface{}, dur time.Duration) error
	Exists(key string) bool
	Get(key string) ([]byte, error)
	Delete(key string) error
}
