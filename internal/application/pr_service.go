package application

import (
	"context"
	"log/slog"
	"pr-management-system/internal/domain"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PRCommand struct {
	PRDetailID  uuid.UUID
	CompanyID   uuid.UUID
	RequesterID uuid.UUID
	ApproverID  uuid.UUID
	ReviewerID  uuid.UUID
	Description string
}

type PRService struct {
	appLogger         *slog.Logger
	pool              *pgxpool.Pool
	PRRepository      domain.PurchaseRequestRepository
	CompanyRepository domain.CompanyRepository
	UserRepository    domain.UserRepository
	PRDetailService   PRDetailService
}

func NewPRService(prRepository domain.PurchaseRequestRepository, companyRepository domain.CompanyRepository, userRepository domain.UserRepository, prDetailService PRDetailService, appLogger *slog.Logger, pool *pgxpool.Pool) *PRService {
	return &PRService{
		PRRepository:      prRepository,
		CompanyRepository: companyRepository,
		UserRepository:    userRepository,
		PRDetailService:   prDetailService,
		appLogger:         appLogger,
		pool:              pool,
	}
}

func (s *PRService) CreatePurchaseRequest(ctx context.Context, cmdPR PRCommand, cmdPRDetail []PRDetailCommand) (*domain.PurchaseRequests, error) {

	newPR := domain.NewPurchaseRequest(cmdPR.CompanyID, cmdPR.RequesterID, cmdPR.ReviewerID, cmdPR.ApproverID, cmdPR.Description)

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	//check if companyID exist
	isCompanyIDExist, err := s.CompanyRepository.ExistsCompanyByID(ctx, newPR.CompanyID)
	if err != nil {
		return nil, err
	}
	if !isCompanyIDExist {
		return nil, domain.ErrCompanyNotFound
	}

	//check if requesterID exist
	isRequesterIDExist, err := s.UserRepository.ExistByUserID(ctx, newPR.RequesterID)
	if err != nil {
		return nil, err
	}
	if !isRequesterIDExist {
		return nil, domain.ErrUserNotFound
	}

	//check if approverID exist
	isApproverIDExist, err := s.UserRepository.ExistByUserID(ctx, newPR.ApproverID)
	if err != nil {
		return nil, err
	}
	if !isApproverIDExist {
		return nil, domain.ErrUserNotFound
	}

	// Save the purchase request
	prID, err := s.PRRepository.Save(ctx, newPR)
	if err != nil {
		return nil, err
	}
	newPR.PRID = prID

	// Attach the generated purchase request ID to each detail before saving.
	for i := range cmdPRDetail {
		cmdPRDetail[i].PRID = prID
	}
	if _, err := s.PRDetailService.InsertBatchPR(ctx, cmdPRDetail); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return newPR, nil

}
