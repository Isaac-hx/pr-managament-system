package domain

import (
	"time"
	"uuid"
)

type Role string

const (
	RoleApprover  Role = "approver"
	RoleRequester Role = "requester"
)

type Users struct {
	UserId    uuid.UUID `json:"user_id"`
	FullName  string    `json:"full_name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ValidateFullName(fullName string) error {
	if fullName == "" || !escapeSymbol.MatchString(fullName) {
		return ErrInvalidFullName
	}
	return nil
}

func IsValidRole(r Role) error {
	switch r {
	case RoleApprover, RoleRequester:
		return ErrInvalidRole
	}
	return nil
}
