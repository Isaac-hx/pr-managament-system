package domain

import (
	"strings"
	"time"
	"uuid"
)

type Role string

const (
	RoleApprover  Role = "approver"
	RoleRequester Role = "requester"
)

type User struct {
	UserId    uuid.UUID `json:"user_id"`
	FullName  string    `json:"full_name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewUser(fullName string, role Role) (*User, error) {
	lowerFullName := strings.ToLower(fullName)
	if err := ValidateFullName(lowerFullName); err != nil {
		return nil, ErrInvalidFullName
	}
	if err := IsValidRole(role); err != nil {
		return nil, ErrInvalidRole
	}

	return &User{
		FullName: lowerFullName,
		Role:     role,
	}, nil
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
		return nil
	}
	return ErrInvalidRole
}

type UserFilter struct {
	UserFilter *Filter
	Role       Role
}

func NewUserFilter(userFilter *Filter, role Role) *UserFilter {
	return &UserFilter{
		UserFilter: userFilter,
		Role:       role,
	}
}
