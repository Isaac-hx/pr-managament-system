package redis

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"pr-management-system/internal/infrastructure/config"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	urlCachePrefix      = "url:"
	notFoundSentinelVal = "__NOT_FOUND__"
)

// CacheRepository mengimplementasikan domain.CacheRepository menggunakan Redis.
type CacheRepository struct {
	client *redis.Client
}

// Memastikan CacheRepository mengimplementasikan domain.CacheRepository saat compile-time
var _ domain.CacheRepository = (*CacheRepository)(nil)

// NewRedisClient menginisialisasi koneksi pool Redis v9.
func NewRedisClient(ctx context.Context, cfg *config.RedisConfig) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	ctxTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := client.Ping(ctxTimeout).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis at %s: %w", addr, err)
	}

	return client, nil
}

// NewCacheRepository membuat instance baru CacheRepository.
func NewCacheRepository(client *redis.Client) *CacheRepository {
	return &CacheRepository{client: client}
}

// Get mengambil original URL dari Redis berdasarkan short code.
func (c *CacheRepository) Get(ctx context.Context, code string) (string, bool, error) {
	key := urlCachePrefix + code
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", false, nil // Cache Miss
		}
		return "", false, err
	}
	return val, true, nil // Cache Hit
}

// Set menyimpan original URL ke Redis dengan TTL.
func (c *CacheRepository) Set(ctx context.Context, code, originalURL string, ttl time.Duration) error {
	key := urlCachePrefix + code
	return c.client.Set(ctx, key, originalURL, ttl).Err()
}

// SetNotFound menyimpan penanda bahwa kode tidak ada untuk mitigasi Cache Penetration.
func (c *CacheRepository) SetNotFound(ctx context.Context, code string, ttl time.Duration) error {
	key := urlCachePrefix + code
	return c.client.Set(ctx, key, notFoundSentinelVal, ttl).Err()
}

// Delete menghapus entri cache.
func (c *CacheRepository) Delete(ctx context.Context, code string) error {
	key := urlCachePrefix + code
	return c.client.Del(ctx, key).Err()
}
