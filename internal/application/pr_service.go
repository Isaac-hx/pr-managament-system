package application

import (
	"context"
	"errors"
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
	StatusPR    domain.StatusPR
}

type PRService struct {
	appLogger          *slog.Logger
	pool               *pgxpool.Pool
	PRRepository       domain.PurchaseRequestRepository
	CompanyRepository  domain.CompanyRepository
	UserRepository     domain.UserRepository
	PRDetailRepository domain.PurchaseRequestDetailRepository
	PRDetailService    PRDetailService
}

func NewPRService(prRepository domain.PurchaseRequestRepository, companyRepository domain.CompanyRepository, userRepository domain.UserRepository, prDetailService PRDetailService, prDetailRepository domain.PurchaseRequestDetailRepository, appLogger *slog.Logger, pool *pgxpool.Pool) *PRService {
	return &PRService{
		PRRepository:       prRepository,
		CompanyRepository:  companyRepository,
		UserRepository:     userRepository,
		PRDetailService:    prDetailService,
		PRDetailRepository: prDetailRepository,
		appLogger:          appLogger,
		pool:               pool,
	}
}

func (s *PRService) CreatePurchaseRequest(ctx context.Context, cmdPR PRCommand, cmdPRDetail []PRDetailCommand) (*domain.PurchaseRequests, error) {

	newPR, err := domain.NewPurchaseRequest(cmdPR.CompanyID, cmdPR.RequesterID, cmdPR.ReviewerID, cmdPR.ApproverID, cmdPR.Description, cmdPR.StatusPR)
	if err != nil {
		s.appLogger.ErrorContext(ctx, "Failed to save data PR", "error", err)
		return nil, err
	}
	var tx pgx.Tx
	if s.pool != nil {
		var err error
		tx, err = s.pool.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			s.appLogger.ErrorContext(ctx, "Failed to save data PR", "error", err)
			return nil, err
		}
		defer tx.Rollback(ctx)
	}

	//check if companyID exist
	isCompanyIDExist, err := s.CompanyRepository.ExistsCompanyByID(ctx, newPR.CompanyID)
	if err != nil {
		s.appLogger.ErrorContext(ctx, "Failed to save data PR", "error", err)

		return nil, err
	}
	if !isCompanyIDExist {
		s.appLogger.ErrorContext(ctx, "Failed to save data PR", "error", domain.ErrCompanyNotFound)
		return nil, domain.ErrCompanyNotFound
	}

	//check if requesterID exist
	isRequesterIDExist, err := s.UserRepository.ExistByUserID(ctx, newPR.RequesterID, domain.RoleRequester)
	if err != nil {
		s.appLogger.ErrorContext(
			ctx, "Failed to save data PR",
			"error", err,
			"requester_id", newPR.RequesterID)

		return nil, err
	}
	if !isRequesterIDExist {
		s.appLogger.ErrorContext(ctx, "Failed to save data PR",
			"error", domain.ErrUserNotFound,
			"requester_id", newPR.RequesterID)
		return nil, domain.ErrUserNotFound
	}

	//check if reviewerID is exist
	//check if requesterID exist
	isReviewerIDExist, err := s.UserRepository.ExistByUserID(ctx, newPR.ReviewerID, domain.RoleReviewer)
	if err != nil {
		s.appLogger.ErrorContext(
			ctx, "Failed to save data PR",
			"error", err,
			"reviewer_id", newPR.ReviewerID,
		)

		return nil, err
	}
	if !isReviewerIDExist {
		s.appLogger.ErrorContext(ctx, "Failed to save data PR",
			"error", domain.ErrUserNotFound,
			"reviewer_id", newPR.ReviewerID)

		return nil, domain.ErrUserNotFound
	}

	//check if approverID exist
	isApproverIDExist, err := s.UserRepository.ExistByUserID(ctx, newPR.ApproverID, domain.RoleApprover)
	if err != nil {
		s.appLogger.ErrorContext(ctx,
			"Failed to save data PR",
			"error", err,
			"approver_id", newPR.ApproverID,
		)
		return nil, err
	}
	if !isApproverIDExist {
		s.appLogger.ErrorContext(
			ctx, "Failed to save data PR",
			"error", domain.ErrUserNotFound,
			"approver_id", newPR.ApproverID)
		return nil, domain.ErrUserNotFound
	}

	// Save the purchase request
	prID, err := s.PRRepository.Save(ctx, newPR)
	if err != nil {
		s.appLogger.ErrorContext(ctx, "Failed to save data", "error", err)
		return nil, err
	}
	newPR.PRID = prID

	// Attach the generated purchase request ID to each detail before saving.
	for i := range cmdPRDetail {
		cmdPRDetail[i].PRID = prID
	}
	if _, err := s.PRDetailService.InsertBatchPR(ctx, cmdPRDetail); err != nil {
		s.appLogger.ErrorContext(ctx, "Failed to insert batch data", "error", err)
		return nil, err
	}

	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			s.appLogger.ErrorContext(ctx, "Failed to commit data", "error", err)
			return nil, err
		}
	}
	s.appLogger.InfoContext(ctx, "Success create a PR", "pr_id", newPR.PRID)
	return newPR, nil

}

func (s *PRService) FetchAllPurchaseRequests(ctx context.Context, prFilter *domain.PRFilter) ([]*domain.PurchaseRequestListsItem, error) {
	listPR, err := s.PRRepository.FindAll(ctx, prFilter)
	if err != nil {
		s.appLogger.ErrorContext(ctx, "failed to fetch all PRs", "error", err)
		return nil, err
	}
	s.appLogger.InfoContext(ctx, "Success fetch all PRs", "count", len(listPR))
	return listPR, nil
}

func (s *PRService) FetchPurchaseRequestByPRID(ctx context.Context, prID uuid.UUID) (*domain.PurchaseRequestWithDetail, error) {
	pr, err := s.PRRepository.FindByPRID(ctx, prID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPRNotFound) {
			s.appLogger.ErrorContext(ctx,
				"Failed to fetch data purchase request by PRID",
				"error", err,
				"pr_id", prID)
			return nil, err

		}
		s.appLogger.ErrorContext(ctx,
			"Failed to fetch data purchase request by PRID",
			"error", err,
			"pr_id", prID)
		return nil, err
	}
	prDetails, err := s.PRDetailRepository.FindAllPRDetailsByPRID(ctx, prID)
	if err != nil {

		s.appLogger.ErrorContext(ctx,
			"failed to fetch data purchase request detail by PRID",
			"error", err,
			"pr_id", prID,
		)
		return nil, err
	}

	return &domain.PurchaseRequestWithDetail{
		PRData:        pr,
		PRDetailsData: prDetails,
	}, nil
}
