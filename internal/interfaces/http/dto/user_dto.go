package dto

import (
	"pr-management-system/internal/domain"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UserRequest struct {
	FullName string `json:"full_name" binding:"required" example:"dimas ananda riyadi"`
	Role     string `json:"role" binding:"required" example:"approval or requester"`
}

type UserResponse struct {
	UserID    uuid.UUID   `json:"user_id,omitempty"`
	FullName  string      `json:"full_name,omitempty"`
	Role      domain.Role `json:"role,omitempty"`
	CreatedAt time.Time   `json:"created_at,omitempty"`
	UpdatedAt time.Time   `json:"updated_at,omitempty"`
}

func (c *UserRequest) Validate() (string, error) {
	newFullName := strings.ToLower(c.FullName)
	err := domain.ValidateFullName(newFullName)
	if err != nil {
		return "", err

	}
	newRole := domain.Role(strings.ToLower(c.Role))
	err = domain.IsValidRole(newRole)
	if err != nil {
		return "", err
	}
	return "", nil
}
