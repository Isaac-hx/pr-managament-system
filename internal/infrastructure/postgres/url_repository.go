package postgres

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// URLRepository implements domain.URLRepository using PostgreSQL via pgxpool.
type URLRepository struct {
	pool *pgxpool.Pool
}

// Memastikan URLRepository mengimplementasikan domain.URLRepository saat compile-time
var _ domain.URLRepository = (*URLRepository)(nil)

// NewURLRepository membuat instance baru URLRepository.
func NewURLRepository(pool *pgxpool.Pool) *URLRepository {
	return &URLRepository{pool: pool}
}

// Save menyimpan entitas URL ke tabel urls.
func (r *URLRepository) Save(ctx context.Context, u *domain.URL) error {
	query := `
		INSERT INTO urls (original_url, short_code, custom_alias, click_count, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := r.pool.QueryRow(ctx, query,
		u.OriginalURL,
		u.ShortCode,
		u.CustomAlias,
		u.ClickCount,
		u.ExpiresAt,
		u.CreatedAt,
		u.UpdatedAt,
	).Scan(&u.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation
			return domain.ErrAliasAlreadyExists
		}
		return fmt.Errorf("postgres save url error: %w", err)
	}

	return nil
}

// FindByShortCode mengambil entitas URL berdasarkan short_code.
func (r *URLRepository) FindByShortCode(ctx context.Context, code string) (*domain.URL, error) {
	query := `
		SELECT id, original_url, short_code, custom_alias, click_count, expires_at, created_at, updated_at
		FROM urls
		WHERE short_code = $1
		LIMIT 1
	`

	var u domain.URL
	err := r.pool.QueryRow(ctx, query, code).Scan(
		&u.ID,
		&u.OriginalURL,
		&u.ShortCode,
		&u.CustomAlias,
		&u.ClickCount,
		&u.ExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrURLNotFound
		}
		return nil, fmt.Errorf("postgres find by code error: %w", err)
	}

	return &u, nil
}

// ExistsByShortCode memeriksa keberadaan short_code secara cepat tanpa fetch full row.
func (r *URLRepository) ExistsByShortCode(ctx context.Context, code string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, code).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("postgres exists check error: %w", err)
	}
	return exists, nil
}

// IncrementClickCount menambah click_count secara atomic di database.
func (r *URLRepository) IncrementClickCount(ctx context.Context, code string) error {
	query := `
		UPDATE urls
		SET click_count = click_count + 1, updated_at = $1
		WHERE short_code = $2
	`
	_, err := r.pool.Exec(ctx, query, time.Now().UTC(), code)
	if err != nil {
		return fmt.Errorf("postgres increment click count error: %w", err)
	}
	return nil
}

// DeleteByShortCode menghapus entri data di database berdasarkan shortcode
func (r *URLRepository) DeleteByShortCode(ctx context.Context, code string) error {
	query := `DELETE FROM urls WHERE short_code = $1`
	_, err := r.pool.Exec(ctx, query, code)
	if err != nil {
		return fmt.Errorf("postgres delete error: %w", err)
	}
	return nil
}
