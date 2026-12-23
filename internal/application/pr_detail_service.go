package application

import (
	"context"
	"fmt"
	"log/slog"
	"pr-management-system/internal/domain"

	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PRDetailCommand struct {
	PRID        uuid.UUID
	ItemName    string
	Description string
	Quantity    int
	PriceItem   *decimal.Decimal
	UserReq     string
}

type PRDetailService struct {
	appLogger          *slog.Logger
	prDetailRepository domain.PurchaseRequestDetailRepository
}

func NewPRDetailService(appLogger *slog.Logger, prDetailRepo domain.PurchaseRequestDetailRepository) *PRDetailService {
	return &PRDetailService{
		appLogger:          appLogger,
		prDetailRepository: prDetailRepo,
	}
}

func (s *PRDetailService) InsertBatchPR(ctx context.Context, cmds []PRDetailCommand) ([]*domain.PurchaseRequestDetail, error) {
	if len(cmds) == 0 {
		s.appLogger.ErrorContext(ctx, "failed to insert batch pr details: batch is empty")
		return nil, domain.ErrEmptyBatch
	}

	prDetailsList := make([]*domain.PurchaseRequestDetail, 0, len(cmds))
	for i, cmd := range cmds {
		item, err := domain.NewPurchaseRequestDetail(
			cmd.PRID,
			cmd.Description,
			cmd.ItemName,
			cmd.Quantity,
			cmd.PriceItem,
			cmd.UserReq,
		)
		if err != nil {
			s.appLogger.ErrorContext(ctx, "failed to create pr detail object", "index", i, "error", err)
			return nil, fmt.Errorf("invalid item %d: %w", i, err)
		}

		prDetailsList = append(prDetailsList, item)
	}

	if err := s.prDetailRepository.SaveBatch(ctx, prDetailsList); err != nil {
		s.appLogger.ErrorContext(ctx, "failed to save batch pr details", "count", len(prDetailsList), "error", err)
		return nil, err
	}

	s.appLogger.InfoContext(ctx, "success insert batch pr details", "count", len(prDetailsList))
	return prDetailsList, nil
}
