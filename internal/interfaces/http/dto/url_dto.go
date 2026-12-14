package dto

import (
	"fmt"
	"pr-management-system/internal/domain"
	"time"
)

// ShortenURLRequest merepresentasikan payload input untuk membuat short URL.
type ShortenURLRequest struct {
	OriginalURL string  `json:"original_url" example:"https://github.com/golang/go"`
	CustomAlias *string `json:"custom_alias,omitempty" example:"go-repo"`
	ExpiresIn   *string `json:"expires_in,omitempty" example:"24h"` // Format durasi Go, contoh: "1h", "24h", "720h"
}

// Validate memeriksa kelayakan data input request DTO sebelum diteruskan ke application service.
func (r *ShortenURLRequest) Validate() (*time.Duration, error) {
	if err := domain.ValidateURL(r.OriginalURL); err != nil {
		return nil, err
	}

	if r.CustomAlias != nil && *r.CustomAlias != "" {
		if err := domain.ValidateAlias(*r.CustomAlias); err != nil {
			return nil, err
		}
	}

	var duration *time.Duration
	if r.ExpiresIn != nil && *r.ExpiresIn != "" {
		d, err := time.ParseDuration(*r.ExpiresIn)
		if err != nil {
			return nil, fmt.Errorf("invalid expires_in format; use time string like '1h', '24h', '7d': %w", err)
		}
		if d <= 0 {
			return nil, fmt.Errorf("expires_in duration must be greater than zero")
		}
		duration = &d
	}

	return duration, nil
}

// ShortenURLResponse merepresentasikan struktur data balasan sukses pemendekan URL.
type ShortenURLResponse struct {
	ShortCode   string     `json:"short_code" example:"go-repo"`
	OriginalURL string     `json:"original_url" example:"https://github.com/golang/go"`
	ShortURL    string     `json:"short_url" example:"http://localhost:8080/go-repo"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" example:"2026-12-01T12:00:00Z"`
	CreatedAt   time.Time  `json:"created_at" example:"2026-11-23T14:00:00Z"`
}

// URLStatsResponse merepresentasikan data analitik metrik performa URL.
type URLStatsResponse struct {
	ShortCode   string     `json:"short_code" example:"go-repo"`
	OriginalURL string     `json:"original_url" example:"https://github.com/golang/go"`
	ShortURL    string     `json:"short_url" example:"http://localhost:8080/go-repo"`
	ClickCount  int64      `json:"click_count" example:"142"`
	IsExpired   bool       `json:"is_expired" example:"false"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" example:"2026-12-01T12:00:00Z"`
	CreatedAt   time.Time  `json:"created_at" example:"2026-11-23T14:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2026-11-23T14:35:00Z"`
}
