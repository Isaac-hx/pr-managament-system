package postgres

import (
	"context"
	"fmt"
	"pr-management-system/internal/domain"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PRRepository struct {
	pool *pgxpool.Pool
}

var _ domain.PurchaseRequestRepository = (*PRRepository)(nil)

func NewPRRepository(pool *pgxpool.Pool) *PRRepository {
	return &PRRepository{pool: pool}
}

func (r *PRRepository) Save(ctx context.Context, pr *domain.PurchaseRequests) (uuid.UUID, error) {
	query := `
		INSERT INTO purchase_requests (company_id, requester_id, reviewer_id, approver_id, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING pr_id
	`
	err := r.pool.QueryRow(ctx, query, pr.CompanyID, pr.RequesterID, pr.ApproverID, pr.Description).Scan(&pr.PRID)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("postgres save purchase request error: %w", err)
	}
	return pr.PRID, nil
}
