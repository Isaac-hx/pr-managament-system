package postgres

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"uuid"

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
	INSERT INTO users(full_name,role)
	VALUES($1,$2)
	RETURNING user_id


	`
	err := u.pool.QueryRow(ctx, query, user.FullName, user.Role).Scan(&user.UserId)
	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}
	return nil
}

func (u *UserRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	query := `
	SELECT user_id,full_name,role,creted_at,updated_at
	FROM users
	WHERE user_id = $1
	LIMIT 1
	`
	var user domain.User
	err := u.pool.QueryRow(ctx, query, userID).Scan(&user.UserId, &user.FullName, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return &user, nil
}

func (u *UserRepository) ExistByUserID(ctx context.Context, userID uuid.UUID) (bool, error) {
	query :=
		`
	SELECT EXISTS(SELECT 1 FROM users WHERE user_id =$1)
	`
	var exist bool
	err := u.pool.QueryRow(ctx, query, userID).Scan(&exist)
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

	query := `
		SELECT user_id, full_name,role,created_at,updated_at
		FROM users
		WHERE full_name ILIKE $1
		AND role = $2
		ORDER BY full_name ` + filter.UserFilter.Order + `
		LIMIT $3 OFFSET $4
	`

	rows, err := r.pool.Query(ctx, query, "%"+filter.UserFilter.Search+"%", filter.Role, filter.UserFilter.Limit, filter.UserFilter.Offset)
	if err != nil {
		return nil, fmt.Errorf("postgres find all users error: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserId, &user.FullName, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres scan user error: %w", err)
		}
		users = append(users, &user)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("postgres rows error: %w", rows.Err())
	}

	return users, nil
}
