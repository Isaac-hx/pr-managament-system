package dto

import (
	"time"

	"github.com/google/uuid"
)

type PRRequest struct {
	CompanyID   uuid.UUID         `json:"company_id" binding:"required"`
	RequesterID uuid.UUID         `json:"requester_id" binding:"required"`
	ReviewerID  uuid.UUID         `json:"reviewer_id" binding:"required"`
	ApproverID  uuid.UUID         `json:"approver_id" binding:"required"`
	Description string            `json:"description" binding:"required"`
	StatusPR    string            `json:"status_pr" binding:"required"`
	Details     []PRDetailRequest `json:"details" binding:"required"`
}

type PRResponse struct {
	PRID        uuid.UUID `json:"pr_id"`
	CompanyID   uuid.UUID `json:"company_id,omitempty"`
	RequesterID uuid.UUID `json:"requester_id,omitempty"`
	ReviewerID  uuid.UUID `json:"reviewer_id,omitempty"`
	ApproverID  uuid.UUID `json:"approver_id,omitempty"`
	Description string    `json:"description,omitempty"`
	StatusPR    string    `json:"status_pr,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type PRWithDetail struct {
	PRResponse        PRResponse         `json:"purchase_request_data"`
	PRDetailsResponse []PRDetailResponse `json:"purchase_request_details_data"`
}
