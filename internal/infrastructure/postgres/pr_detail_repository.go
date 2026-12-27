package postgres

import (
	"context"
	"fmt"
	"pr-management-system/internal/domain"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PRDetailRepository struct {
	pool *pgxpool.Pool
}

var _ domain.PurchaseRequestDetailRepository = (*PRDetailRepository)(nil)

func NewPurchaseRequestDetailRepo(pool *pgxpool.Pool) *PRDetailRepository {
	return &PRDetailRepository{
		pool: pool,
	}
}
func (pr *PRDetailRepository) SaveBatch(ctx context.Context, prDetails []*domain.PurchaseRequestDetail) error {
	batch := &pgx.Batch{}
	query :=
		`
		INSERT INTO purchase_request_detail(pr_id,description,item_name,quantity,user_req,price_item)
		VALUES($1,$2,$3,$4,$5,$6)
	`

	for _, item := range prDetails {
		batch.Queue(query, item.PRID, item.Description, item.ItemName, item.Quantity, item.UserReq, item.PriceItem)
	}
	br := pr.pool.SendBatch(ctx, batch)
	defer br.Close()

	// 3. Read each result in order to check for errors
	for i := 0; i < len(prDetails); i++ {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("batch item %d failed: %w", i, err)
		}
	}
	return br.Close()
}

func (pr *PRDetailRepository) ExistPRDetailByID(ctx context.Context, prDetailID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM purchase_request_detail WHERE pr_req_id = $1)`

	var exist bool
	err := pr.pool.QueryRow(ctx, query, prDetailID).Scan(&exist)
	if err != nil {
		return false, err
	}
	return exist, nil
}
func (pr *PRDetailRepository) FindByPRID(ctx context.Context, prDetailID uuid.UUID) (*domain.PurchaseRequestDetail, error) {
	query := `SELECT pr_req_id, pr_id, item_name, specification, quantity, price_item, user_req, created_at FROM purchase_request_detail WHERE pr_id = $1`
	var prDetail domain.PurchaseRequestDetail
	err := pr.pool.QueryRow(ctx, query, prDetailID).Scan(&prDetail.PRDetailID, &prDetail.PRID, &prDetail.ItemName, &prDetail.Description, &prDetail.Quantity, &prDetail.PriceItem, &prDetail.UserReq, &prDetail.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &prDetail, nil
}

func (pr *PRDetailRepository) FindAllPRDetailsByPRID(ctx context.Context, prID uuid.UUID) ([]*domain.PurchaseRequestDetail, error) {
	query :=
		`
	SELECT 
	pr_detail_id,
	pr_id,
	item_name,
	description,
	quantity,
	user_req,
	price_item
	FROM purchase_request_detail
	WHERE pr_id = $1
	`
	rows, err := pr.pool.Query(ctx, query, prID)
	if err != nil {
		return nil, fmt.Errorf("postgres find all pr details error %v", err)
	}
	defer rows.Close()

	prDetails := make([]*domain.PurchaseRequestDetail, 0)
	for rows.Next() {
		var prDetail domain.PurchaseRequestDetail
		if err := rows.Scan(&prDetail.PRDetailID, &prDetail.PRID, &prDetail.ItemName, &prDetail.Description, &prDetail.Quantity, &prDetail.UserReq, &prDetail.PriceItem); err != nil {
			return nil, fmt.Errorf("postgres scan all pr details error %v", err)
		}
		prDetails = append(prDetails, &prDetail)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows error all pr details %v", err)
	}
	return prDetails, nil
}
