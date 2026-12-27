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

type PRRepository struct {
	pool *pgxpool.Pool
}

var _ domain.PurchaseRequestRepository = (*PRRepository)(nil)

func NewPRRepository(pool *pgxpool.Pool) *PRRepository {
	return &PRRepository{pool: pool}
}

func (r *PRRepository) Save(ctx context.Context, pr *domain.PurchaseRequests) (uuid.UUID, error) {
	query := `
		INSERT INTO purchase_requests (company_id, requester_id, reviewer_id, approver_id, description,status_pr)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING pr_id
	`
	err := r.pool.QueryRow(ctx, query, pr.CompanyID, pr.RequesterID, pr.ReviewerID, pr.ApproverID, pr.Description, pr.StatusPR).Scan(&pr.PRID)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("postgres save purchase request error: %w", err)
	}
	return pr.PRID, nil
}

func (r *PRRepository) FindAll(ctx context.Context, filter *domain.PRFilter) ([]*domain.PurchaseRequestListsItem, error) {
	var (
		conditions []string
		args       []any
		query      = `SELECT 
		pr.pr_id,
		pr.status_pr,
		pr.description,
		pr.created_at,

		c.company_id,
		c.company_name,

		pr.requester_id,
		req.full_name AS requester_name,

		pr.reviewer_id,
		rev.full_name AS reviewer_name,

		pr.approver_id,
		appr.full_name AS approver_name

		FROM purchase_requests pr
		JOIN companies c ON c.company_id = pr.company_id
		JOIN users req ON req.user_id = pr.requester_id
		LEFT JOIN users rev ON rev.user_id = pr.reviewer_id
		LEFT JOIN users appr ON appr.user_id = pr.approver_id 
		`
		orderDir = "ASC"
		limit    = 10
		offset   = 0
	)

	if filter != nil {
		if search := strings.TrimSpace(filter.PRFilter.Search); search != "" {
			p1 := len(args) + 1
			p2 := len(args) + 2
			conditions = append(conditions, fmt.Sprintf("(c.company_name ILIKE $%d OR req.full_name ILIKE $%d)", p1, p2))
			pattern := "%" + search + "%"
			args = append(args, pattern, pattern)
		}

		if statusPR := strings.TrimSpace(string(filter.StatusPR)); statusPR != "" {
			conditions = append(conditions, fmt.Sprintf("pr.status_pr = $%d", len(args)+1))
			args = append(args, statusPR)
		}

		if strings.EqualFold(strings.TrimSpace(string(filter.PRFilter.Order)), "desc") {
			orderDir = "DESC"
		}

		if filter.PRFilter.Limit > 0 {
			limit = filter.PRFilter.Limit
		}
		if filter.PRFilter.Offset > 0 {
			offset = filter.PRFilter.Offset
		}
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += fmt.Sprintf(
		" ORDER BY created_at %s LIMIT $%d OFFSET $%d",
		orderDir,
		len(args)+1,
		len(args)+2,
	)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres find all PR error: %w", err)
	}
	defer rows.Close()

	listPR := make([]*domain.PurchaseRequestListsItem, 0)
	for rows.Next() {
		var pr domain.PurchaseRequestListsItem
		if err := rows.Scan(&pr.PRID, &pr.StatusPR, &pr.Description, &pr.CreatedAt, &pr.CompanyID, &pr.CompanyName, &pr.RequesterID, &pr.RequesterName, &pr.ReviewerID, &pr.ReviewerName, &pr.ApproverID, &pr.ApproverName); err != nil {
			return nil, fmt.Errorf("postgres scan PR error: %w", err)
		}
		listPR = append(listPR, &pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows error: %w", err)
	}

	return listPR, nil
}

func (r *PRRepository) FindByPRID(ctx context.Context, prID uuid.UUID) (*domain.PurchaseRequestListsItem, error) {
	query :=
		`SELECT 
		pr.pr_id,
		pr.status_pr,
		pr.description,
		pr.created_at,

		c.company_id,
		c.company_name,

		pr.requester_id,
		req.full_name AS requester_name,

		pr.reviewer_id,
		rev.full_name AS reviewer_name,

		pr.approver_id,
		appr.full_name AS approver_name

		FROM purchase_requests pr
		JOIN companies c ON c.company_id = pr.company_id
		JOIN users req ON req.user_id = pr.requester_id
		LEFT JOIN users rev ON rev.user_id = pr.reviewer_id
		LEFT JOIN users appr ON appr.user_id = pr.approver_id 
		WHERE pr.pr_id = $1
		LIMIT 1
	`

	var pr domain.PurchaseRequestListsItem
	err := r.pool.QueryRow(ctx, query, prID).Scan(&pr.PRID, &pr.StatusPR, &pr.Description, &pr.CreatedAt, &pr.CompanyID, &pr.CompanyName, &pr.RequesterID, &pr.RequesterName, &pr.ReviewerID, &pr.ReviewerName, &pr.ApproverID, &pr.ApproverName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrInvalidPRNotFound
		}
		return nil, fmt.Errorf("postgres error find purchase request by id %v error %v", prID, err)
	}
	return &pr, nil

}
