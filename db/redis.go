// db/redis.go
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func InitRedis(url, password string) (*redis.Client, error) {
	// Check empty URL
	if url == "" {
		return nil, fmt.Errorf("Redis URL is empty")
	}

	// Parse Redis URL (supports rediss:// and TLS automatically)
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("invalid Redis URL: %w", err)
	}

	// Connection pool configuration
	options.DB = 0
	options.PoolSize = 100
	options.MinIdleConns = 10

	// Create Redis client
	client := redis.NewClient(options)

	// Verify Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return client, nil
}
