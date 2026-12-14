package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RateLimiter mengimplementasikan algoritma Sliding Window Rate Limiting berbasis Redis Sorted Set (ZSET).
// Mengapa Sliding Window ZSET?
// Dibandingkan Fixed Window Counter yang rentan lonjakan traffic 2x lipat di perbatasan pergantian menit,
// Sliding Window menghitung secara presisi jumlah request dalam rentang waktu bergerak [now - window, now].
type RateLimiter struct {
	client *redis.Client
	limit  int64
	window time.Duration
}

// RateLimitResult menyimpan metadata status rate limit untuk disematkan pada HTTP Response Headers.
type RateLimitResult struct {
	Allowed    bool
	Limit      int64
	Remaining  int64
	RetryAfter time.Duration
}

// NewRateLimiter membuat instance baru RateLimiter.
func NewRateLimiter(client *redis.Client, limit int64, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

// Allow memeriksa apakah request dari identifier (misal: IP address) diizinkan atau melebihi kuota.
func (rl *RateLimiter) Allow(ctx context.Context, identifier string) (*RateLimitResult, error) {
	key := fmt.Sprintf("ratelimit:%s", identifier)
	now := time.Now()
	nowNano := now.UnixNano()
	clearBeforeNano := now.Add(-rl.window).UnixNano()

	// Gunakan Redis Pipeline / Transaction untuk mengeksekusi operasi secara atomik
	pipe := rl.client.TxPipeline()

	// 1. Hapus entri request yang sudah berada di luar rentang sliding window
	pipe.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(clearBeforeNano, 10))

	// 2. Hitung jumlah request yang valid dalam jendela waktu aktif
	countCmd := pipe.ZCard(ctx, key)

	// 3. Jalankan pipeline awal untuk mendapatkan hitungan
	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("rate limiter pipeline error: %w", err)
	}

	currentCount := countCmd.Val()

	// 4. Jika kuota sudah habis
	if currentCount >= rl.limit {
		// Ambil timestamp request tertua dalam window untuk menghitung Retry-After secara akurat
		oldestRange := rl.client.ZRangeWithScores(ctx, key, 0, 0).Val()
		retryAfter := rl.window
		if len(oldestRange) > 0 {
			oldestNano := int64(oldestRange[0].Score)
			oldestTime := time.Unix(0, oldestNano)
			elapsed := now.Sub(oldestTime)
			if elapsed < rl.window {
				retryAfter = rl.window - elapsed
			}
		}

		return &RateLimitResult{
			Allowed:    false,
			Limit:      rl.limit,
			Remaining:  0,
			RetryAfter: retryAfter,
		}, nil
	}

	// 5. Jika kuota masih ada, tambahkan request saat ini ke ZSET
	member := fmt.Sprintf("%d-%s", nowNano, uuid.New().String()[:8])
	pipe2 := rl.client.TxPipeline()
	pipe2.ZAdd(ctx, key, redis.Z{
		Score:  float64(nowNano),
		Member: member,
	})
	// Pasang TTL pada key agar memory Redis tidak bocor ketika client tidak aktif
	pipe2.Expire(ctx, key, rl.window*2)
	_, err = pipe2.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("rate limiter record error: %w", err)
	}

	remaining := rl.limit - (currentCount + 1)
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:    true,
		Limit:      rl.limit,
		Remaining:  remaining,
		RetryAfter: 0,
	}, nil
}
