package dto

import (
	"time"

	"github.com/google/uuid"
)

type PRRequest struct {
	CompanyID   uuid.UUID         `json:"company_id" binding:"required"`
	RequesterID uuid.UUID         `json:"requester_id" binding:"required"`
	ApproverID  uuid.UUID         `json:"approver_id" binding:"required"`
	Description string            `json:"description" binding:"required"`
	Details     []PRDetailRequest `json:"details" binding:"required"`
}

type PRResponse struct {
	PRID        uuid.UUID `json:"pr_id"`
	CompanyID   uuid.UUID `json:"company_id,omitempty"`
	RequesterID uuid.UUID `json:"requester_id,omitempty"`
	ApproverID  uuid.UUID `json:"approver_id,omitempty"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}
