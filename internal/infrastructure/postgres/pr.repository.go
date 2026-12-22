package postgres

import (
	"context"

	"project-go/pr-management-system/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PRRepository struct {
	pool *pgxpool.Pool
}

func NewPRRepository(pool *pgxpool.Pool) domain.PRRepository {
	return &PRRepository{pool: pool}
}

func (pr *PRRepository) Create(ctx context.Context, pr *domain.PurchaseRequest) error {
	query := `INSERT INTO purchase_requests(pr_id,subject,user_id,description,status,created_at) VALUES($1,$2,$3,$4,$5,$6)`
	_, err := pr.pool.Exec(ctx, query, pr.PRID, pr.Subject, pr.UserID, pr.Description, pr.Status, pr.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}
func (pr *PRRepository) GetAll(ctx context.Context) ([]domain.PurchaseRequest, error) {
	query := `SELECT pr_id,subject,user_id,description,status,created_at,updated_at FROM purchase_requests`
	rows, err := pr.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var prs []domain.PurchaseRequest
	for rows.Next() {
		var pr domain.PurchaseRequest
		err := rows.Scan(&pr.PRID, &pr.Subject, &pr.UserID, &pr.Description, &pr.Status, &pr.CreatedAt, &pr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}
	return prs, nil
}
func (pr *PRRepository) GetByID(ctx context.Context, prID uuid.UUID) (*domain.PurchaseRequest, error) {
	query := `SELECT pr_id,subject,user_id,description,status,created_at,updated_at FROM purchase_requests WHERE pr_id = $1`
	var pr domain.PurchaseRequest
	err := pr.pool.QueryRow(ctx, query, prID).Scan(&pr.PRID, &pr.Subject, &pr.UserID, &pr.Description, &pr.Status, &pr.CreatedAt, &pr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &pr, nil
}
func (pr *PRRepository) Update(ctx context.Context, pr *domain.PurchaseRequest) error {
	query := `UPDATE purchase_requests SET subject = $1,user_id = $2,description = $3,status = $4,created_at = $5,updated_at = $6 WHERE pr_id = $7`
	_, err := pr.pool.Exec(ctx, query, pr.Subject, pr.UserID, pr.Description, pr.Status, pr.CreatedAt, pr.UpdatedAt, pr.PRID)
	if err != nil {
		return err
	}
	return nil
}
func (pr *PRRepository) Delete(ctx context.Context, prID uuid.UUID) error {
	query := `DELETE FROM purchase_requests WHERE pr_id = $1`
	_, err := pr.pool.Exec(ctx, query, prID)
	if err != nil {
		return err
	}
	return nil
}
