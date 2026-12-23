package dto

import (
	"pr-management-system/internal/domain"

	"github.com/google/uuid"
)

type CompanyRequest struct {
	CompanyName string `json:"company_name" binding:"required" example:"PT. INDOGUNA"`
}

type CompanyResponse struct {
	CompanyID   uuid.UUID `json:"company_id,omitempty"`
	CompanyName string    `json:"company_name,omitempty" example:"PT. INDOGUNA"`
}

func (c *CompanyRequest) Validate() (string, error) {
	newCompanyName, err := domain.NormalizeAndValidateCompanyName(c.CompanyName)
	if err != nil {
		return "", err
	}

	return newCompanyName, nil
}
