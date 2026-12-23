package domain

import (
	"html"
	"time"

	"github.com/google/uuid"
)

type PurchaseRequests struct {
	PRID        uuid.UUID `json:"pr_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	RequesterID uuid.UUID `json:"requester_id"`
	ReviewerID  uuid.UUID `json:"reviewer_id"`
	ApproverID  uuid.UUID `json:"approver_id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewPurchaseRequest(companyID, requesterID, reviewerID, approverID uuid.UUID, description string) *PurchaseRequests {
	pr := &PurchaseRequests{
		CompanyID:   companyID,
		RequesterID: requesterID,
		ReviewerID:  reviewerID,
		ApproverID:  approverID,
		Description: html.EscapeString(description),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return pr
}
