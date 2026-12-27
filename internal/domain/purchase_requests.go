package domain

import (
	"html"
	"time"

	"github.com/google/uuid"
)

type StatusPR string

const (
	StatusRequested StatusPR = "requested"
	StatusDelivered StatusPR = "delivered"
	StatusCanceled  StatusPR = "cancelled"
)

type PurchaseRequestListsItem struct {
	PurchaseRequests
	CompanyName   string `json:"company_name"`
	RequesterName string `json:"requester_name"`
	ApproverName  string `json:"approver_name"`
	ReviewerName  string `json:"reviewer_name"`
}

type PurchaseRequestWithDetail struct {
	PRData        *PurchaseRequestListsItem
	PRDetailsData []*PurchaseRequestDetail
}

type PurchaseRequests struct {
	PRID        uuid.UUID `json:"pr_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	RequesterID uuid.UUID `json:"requester_id"`
	ReviewerID  uuid.UUID `json:"reviewer_id"`
	ApproverID  uuid.UUID `json:"approver_id"`
	Description string    `json:"description"`
	StatusPR    StatusPR  `json:"status_pr"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewPurchaseRequest(companyID, requesterID, reviewerID, approverID uuid.UUID, description string, statusPR StatusPR) (*PurchaseRequests, error) {
	err := IsValidStatusPR(statusPR)
	if err != nil {
		return nil, err
	}
	pr := &PurchaseRequests{
		CompanyID:   companyID,
		RequesterID: requesterID,
		ReviewerID:  reviewerID,
		ApproverID:  approverID,
		Description: html.EscapeString(description),
		StatusPR:    statusPR,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return pr, nil
}

func IsValidStatusPR(statusPR StatusPR) error {
	switch statusPR {
	case StatusRequested, StatusDelivered, StatusCanceled:
		return nil
	}
	return ErrInvalidStatusPR
}

type PRFilter struct {
	PRFilter *Filter
	StatusPR StatusPR
}

func NewPRFilter(prFilter *Filter, statusPR StatusPR) (*PRFilter, error) {
	err := IsValidStatusPR(statusPR)
	if err != nil {
		return nil, err
	}
	return &PRFilter{
		PRFilter: prFilter,
		StatusPR: statusPR,
	}, nil
}
