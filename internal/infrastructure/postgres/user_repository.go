package postgres

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"strings"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

var _ domain.UserRepository = (*UserRepository)(nil)

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}
func (u *UserRepository) Save(ctx context.Context, user *domain.User) error {
	query := `
	INSERT INTO users(full_name,role_status)
	VALUES($1,$2)
	RETURNING user_id


	`
	err := u.pool.QueryRow(ctx, query, user.FullName, user.RoleStatus).Scan(&user.UserID)
	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}
	return nil
}

func (u *UserRepository) FindByUserID(ctx context.Context, UserID uuid.UUID) (*domain.User, error) {
	query := `
	SELECT user_id,full_name,role_status,creted_at,updated_at
	FROM users
	WHERE user_id = $1
	LIMIT 1
	`
	var user domain.User
	err := u.pool.QueryRow(ctx, query, UserID).Scan(&user.UserID, &user.FullName, &user.RoleStatus, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return &user, nil
}

func (u *UserRepository) ExistByUserID(ctx context.Context, UserID uuid.UUID) (bool, error) {
	query :=
		`
	SELECT EXISTS(SELECT 1 FROM users WHERE user_id =$1)
	`
	var exist bool
	err := u.pool.QueryRow(ctx, query, UserID).Scan(&exist)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, domain.ErrUserNotFound
		}
		return false, fmt.Errorf("failed to find user: %w", err)
	}
	return exist, nil

}

func (u *UserRepository) ExistByFullName(ctx context.Context, fullName string) (bool, error) {
	query :=
		`
		SELECT EXISTS(SELECT 1 FROM users WHERE full_name=$1)
	`
	var exist bool
	err := u.pool.QueryRow(ctx, query, fullName).Scan(&exist)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, domain.ErrUserNotFound
		}
		return false, fmt.Errorf("failed to find full name: %w", err)
	}
	return exist, nil
}
func (r *UserRepository) FindAll(ctx context.Context, filter *domain.UserFilter) ([]*domain.User, error) {
	var (
		conditions []string
		args       []any
		argIdx     = 1
		orderDir   = "ASC"
		limit      int
		offset     int
	)

	if filter != nil {
		if search := strings.TrimSpace(filter.UserFilter.Search); search != "" {
			conditions = append(conditions, fmt.Sprintf("full_name ILIKE $%d", argIdx))
			args = append(args, "%"+search+"%")
			argIdx++
		}

		if filter.Role != "" {
			conditions = append(conditions, fmt.Sprintf("role_status = $%d", argIdx))
			args = append(args, filter.Role)
			argIdx++
		}

		if strings.EqualFold(strings.TrimSpace(string(filter.UserFilter.Order)), "desc") {
			orderDir = "DESC"
		}

		limit = filter.UserFilter.Limit
		offset = filter.UserFilter.Offset
	}

	query := `SELECT user_id, full_name, role_status, created_at, updated_at FROM users`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY full_name %s", orderDir)

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, limit)
		argIdx++

		if offset < 0 {
			offset = 0
		}
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, offset)
		argIdx++
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres find all users error: %w", err)
	}
	defer rows.Close()

	users := make([]*domain.User, 0)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserID, &user.FullName, &user.RoleStatus, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres scan user error: %w", err)
		}
		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows error: %w", err)
	}

	return users, nil
}
