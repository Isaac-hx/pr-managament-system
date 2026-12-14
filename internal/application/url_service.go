package application

import (
	"context"
	"errors"
	"log/slog"
	"pr-management-system/internal/domain"
	"pr-management-system/pkg/base62"
	"time"
)

const (
	defaultShortCodeLength = 7
	maxCollisionRetries    = 5
	defaultCacheTTL        = 24 * time.Hour
	notFoundCacheTTL       = 3 * time.Minute // TTL pendek untuk mitigasi Cache Penetration
)

// ShortenURLCommand adalah parameter input untuk use case pembuatan short URL.
type ShortenURLCommand struct {
	OriginalURL string
	CustomAlias *string
	ExpiresIn   *time.Duration
}

// URLService adalah Application Service yang mengorkestrasi logika bisnis URL Shortener.
// Service ini menghubungkan Domain Invariants dengan Port/Interface (Repository & Cache).
type URLService struct {
	urlRepo   domain.URLRepository
	cacheRepo domain.CacheRepository
	logger    *slog.Logger
}

// NewURLService membuat instance baru dari URLService (Dependency Injection via Constructor).
func NewURLService(urlRepo domain.URLRepository, cacheRepo domain.CacheRepository, logger *slog.Logger) *URLService {
	return &URLService{
		urlRepo:   urlRepo,
		cacheRepo: cacheRepo,
		logger:    logger,
	}
}

// ShortenURL mengeksekusi logika pemendekan URL, termasuk collision handling dan custom alias.
func (s *URLService) ShortenURL(ctx context.Context, cmd ShortenURLCommand) (*domain.URL, error) {
	var expiresAt *time.Time
	if cmd.ExpiresIn != nil && *cmd.ExpiresIn > 0 {
		exp := time.Now().UTC().Add(*cmd.ExpiresIn)
		expiresAt = &exp
	}

	var shortCode string

	if cmd.CustomAlias != nil && *cmd.CustomAlias != "" {
		// 1. Kasus Custom Alias
		alias := *cmd.CustomAlias
		if err := domain.ValidateAlias(alias); err != nil {
			return nil, err
		}

		exists, err := s.urlRepo.ExistsByShortCode(ctx, alias)
		if err != nil {
			s.logger.Error("failed checking alias existence", "alias", alias, "error", err)
			return nil, err
		}
		if exists {
			return nil, domain.ErrAliasAlreadyExists
		}
		shortCode = alias
	} else {
		// 2. Kasus Auto-generated Base62 dengan mekanisme Collision Retries
		var generated string
		var err error
		var collisionResolved bool

		for attempt := 1; attempt <= maxCollisionRetries; attempt++ {
			generated, err = base62.GenerateRandom(defaultShortCodeLength)
			if err != nil {
				s.logger.Error("failed to generate random base62 string", "attempt", attempt, "error", err)
				return nil, err
			}

			exists, err := s.urlRepo.ExistsByShortCode(ctx, generated)
			if err != nil {
				s.logger.Error("failed checking short code existence", "attempt", attempt, "error", err)
				return nil, err
			}

			if !exists {
				collisionResolved = true
				break
			}
			s.logger.Warn("short code collision detected, retrying...", "code", generated, "attempt", attempt)
		}

		if !collisionResolved {
			s.logger.Error("exhausted collision retries for generating short code")
			return nil, domain.ErrCodeGenerationFailed
		}
		shortCode = generated
	}

	// 3. Bangun Domain Entity dengan invariant checks
	urlEntity, err := domain.NewURL(cmd.OriginalURL, shortCode, cmd.CustomAlias, expiresAt)
	if err != nil {
		return nil, err
	}

	// 4. Simpan ke database utama
	if err := s.urlRepo.Save(ctx, urlEntity); err != nil {
		s.logger.Error("failed to save URL to repository", "code", shortCode, "error", err)
		return nil, err
	}

	// 5. Pre-warm Redis cache (opsional, meningkatkan respon redirect awal)
	if s.cacheRepo != nil {
		ttl := defaultCacheTTL
		if expiresAt != nil {
			ttl = time.Until(*expiresAt)
		}
		if ttl > 0 {
			_ = s.cacheRepo.Set(ctx, shortCode, urlEntity.OriginalURL, ttl)
		}
	}

	s.logger.Info("short url successfully created", "code", shortCode, "original_url", urlEntity.OriginalURL)
	return urlEntity, nil
}

// GetOriginalURL mengembalikan URL asli untuk kebutuhan Redirect (HTTP 302/301).
// Menerapkan pola Cache-Aside (Lazy Loading) dan proteksi terhadap Cache Penetration.
func (s *URLService) GetOriginalURL(ctx context.Context, code string) (string, error) {
	// -------------------------------------------------------------
	// Langkah 1: Cek Cache Redis (Cache-Aside pattern)
	// -------------------------------------------------------------
	if s.cacheRepo != nil {
		cachedURL, found, err := s.cacheRepo.Get(ctx, code)
		if err == nil && found {
			// Jika penanda "__NOT_FOUND__" ditemukan di cache (Cache Penetration defense hit)
			if cachedURL == "__NOT_FOUND__" {
				s.logger.Debug("cache penetration hit: code marked as not found in redis", "code", code)
				return "", domain.ErrURLNotFound
			}

			s.logger.Debug("cache hit for short code", "code", code)
			// Catat klik secara asynchronous agar tidak membebani latency redirect
			go s.recordClick(code)
			return cachedURL, nil
		}
		s.logger.Debug("cache miss for short code", "code", code)
	}

	// -------------------------------------------------------------
	// Langkah 2: Cache Miss -> Query Database PostgreSQL
	// -------------------------------------------------------------
	urlEntity, err := s.urlRepo.FindByShortCode(ctx, code)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			// Mitigasi Cache Penetration: simpan penanda kosong/not-found dengan TTL singkat
			// agar request jahat/berulang ke kode yang tidak ada tidak membanjiri PostgreSQL.
			if s.cacheRepo != nil {
				_ = s.cacheRepo.SetNotFound(ctx, code, notFoundCacheTTL)
			}
			return "", domain.ErrURLNotFound
		}
		s.logger.Error("database error while querying short code", "code", code, "error", err)
		return "", err
	}

	// -------------------------------------------------------------
	// Langkah 3: Validasi Masa Kedaluwarsa (TTL)
	// -------------------------------------------------------------
	if urlEntity.IsExpired() {
		// Hapus dari cache jika tersimpan
		if s.cacheRepo != nil {
			_ = s.cacheRepo.Delete(ctx, code)
		}
		return "", domain.ErrURLExpired
	}

	// -------------------------------------------------------------
	// Langkah 4: Tulis ke Cache Redis (Lazy Loading)
	// -------------------------------------------------------------
	if s.cacheRepo != nil {
		ttl := defaultCacheTTL
		if urlEntity.ExpiresAt != nil {
			ttl = time.Until(*urlEntity.ExpiresAt)
		}
		if ttl > 0 {
			_ = s.cacheRepo.Set(ctx, code, urlEntity.OriginalURL, ttl)
		}
	}

	// -------------------------------------------------------------
	// Langkah 5: Update Click Count & Return
	// -------------------------------------------------------------
	go s.recordClick(code)
	return urlEntity.OriginalURL, nil
}

// GetURLStats mengembalikan informasi analitik URL (click count, created_at, status).
func (s *URLService) GetURLStats(ctx context.Context, code string) (*domain.URL, error) {
	urlEntity, err := s.urlRepo.FindByShortCode(ctx, code)
	if err != nil {
		return nil, err
	}
	return urlEntity, nil
}

// recordClick mencatat jumlah klik ke database di background worker.
func (s *URLService) recordClick(code string) {
	// Gunakan background context yang independen dari HTTP request context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.urlRepo.IncrementClickCount(ctx, code); err != nil {
		s.logger.Error("failed to increment click count in background", "code", code, "error", err)
	}
}
