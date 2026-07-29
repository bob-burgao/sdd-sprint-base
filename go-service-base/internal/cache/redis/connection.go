package redis

import (
	"sync"

	"github.com/redis/go-redis/v9"
)

var (
	clientInstance *redis.Client
	once           sync.Once
)

// GetClient retorna o singleton do cliente Redis.
func GetClient(addr, password string, db int) *redis.Client {
	once.Do(func() {
		clientInstance = redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		})
	})

	return clientInstance
}
