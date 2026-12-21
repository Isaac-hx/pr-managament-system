package postgres

import (
	"context"
	"fmt"
	"pr-management-system/internal/domain"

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
		INSERT INTO purchase_requests_detail(pr_id,item_name,description,quantity,price_item,user_req)
		VALUES($1,$2,$3,$4,$5,$6)
	`

	for _, item := range prDetails {
		batch.Queue(query, item.PRID, item.ItemName, item.Description, item.Quantity, item.PriceItem, item.UserReq)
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
