package domain

import (
	"net/url"
	"regexp"
	"strings"
	"time"
)

var aliasRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,30}$`)

// URL merepresentasikan entitas inti (Core Entity) dalam Domain URL Shortener.
// Sesuai prinsip DDD, Entity memiliki identitas unik dan merangkum logika/aturan bisnis
// (Business Invariants) agar tidak terjadi state yang tidak valid.
type URL struct {
	ID          int64      `json:"id"`
	OriginalURL string     `json:"original_url"`
	ShortCode   string     `json:"short_code"`
	CustomAlias *string    `json:"custom_alias,omitempty"`
	ClickCount  int64      `json:"click_count"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewURL adalah Entity Factory Method untuk membuat instance URL baru dengan validasi invariant.
func NewURL(originalURL, shortCode string, customAlias *string, expiresAt *time.Time) (*URL, error) {
	if err := ValidateURL(originalURL); err != nil {
		return nil, err
	}

	if customAlias != nil {
		alias := strings.TrimSpace(*customAlias)
		if err := ValidateAlias(alias); err != nil {
			return nil, err
		}
		customAlias = &alias
		shortCode = alias // Jika custom alias diberikan, short code bernilai sama dengan alias
	}

	now := time.Now().UTC()
	return &URL{
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CustomAlias: customAlias,
		ClickCount:  0,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// IsExpired memeriksa apakah URL telah kedaluwarsa berdasarkan waktu saat ini.
func (u *URL) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*u.ExpiresAt)
}

// IncrementClick meningkatkan jumlah klik secara atomik pada entitas.
func (u *URL) IncrementClick() {
	u.ClickCount++
	u.UpdatedAt = time.Now().UTC()
}

// ValidateURL memvalidasi apakah string merupakan URL yang valid dan menggunakan skema http atau https.
func ValidateURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ErrInvalidURL
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return ErrInvalidURL
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidURL
	}

	if parsed.Host == "" {
		return ErrInvalidURL
	}

	return nil
}

// ValidateAlias memvalidasi format custom alias (hanya alfanumerik, dash, underscore; 3-30 karakter).
func ValidateAlias(alias string) error {
	if !aliasRegex.MatchString(alias) {
		return ErrInvalidAlias
	}
	return nil
}
