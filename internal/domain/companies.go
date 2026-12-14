package domain

import (
	"regexp"
	"uuid"
)

// Struct object for company data
type Company struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
}

var escapeSymbol = regexp.MustCompile(`<[^>]*>`)

func ValidateCompanyName(companyName string) error {
	if companyName == "" || !escapeSymbol.MatchString(companyName) {
		return ErrInvalidCompanyName
	}
	return nil

}
