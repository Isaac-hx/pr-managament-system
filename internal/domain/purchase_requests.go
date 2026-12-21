package domain

import (
	"time"
	"uuid"
)

type PurchaseRequests struct {
	PRID        uuid.UUID `json:"pr_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	RequesterID uuid.UUID `json:"requester_id"`
	ApproverID  uuid.UUID `json:"approver_id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
