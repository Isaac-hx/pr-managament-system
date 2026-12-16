package domain

import (
	"regexp"
	"strings"
	"uuid"
)

var escapeSymbol = regexp.MustCompile(`<[^>]*>`)

// Struct object for company data
type Company struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
}
type CompanyFilter struct {
	Search string
	Limit  int
	Page   int
	Order  string
	Offset int
}

// Construct factory to return domain
func NewCompany(companyName string) (*Company, error) {
	newCommpanyName, err := NormalizeAndValidateCompanyName(companyName)
	if err != nil {
		return nil, err
	}
	return &Company{
		CompanyName: newCommpanyName,
	}, nil

}
func NormalizeAndValidateCompanyFilter(filter *CompanyFilter) error {
	if filter == nil {
		return ErrInvalidCompanyFilter
	}
	filter.Search = strings.TrimSpace(filter.Search)

	switch {
	case filter.Limit < 1:
		filter.Limit = 10
	case filter.Limit > 100:
		filter.Limit = 100
	}

	if filter.Page < 0 {
		filter.Page = 0
	}
	filter.Offset = (filter.Page - 1) * filter.Limit
	order := strings.ToLower(strings.TrimSpace(filter.Order))
	if order == "" {
		order = "asc"
	}
	if order != "asc" && order != "desc" {
		return ErrInvalidCompanyFilter
	}
	filter.Order = order

	return nil
}

func NormalizeAndValidateCompanyName(rawName string) (string, error) {
	cleaned := strings.Join(strings.Fields(rawName), " ")
	if cleaned == "" {
		return "", ErrInvalidCompanyName
	}

	upper := strings.ToUpper(cleaned)

	switch {
	case strings.HasPrefix(upper, "PT "):
		// Sudah diawali "PT "
	case strings.HasPrefix(upper, "PT."):
		// Ubah "PT.NAMA" atau "PT. NAMA" menjadi "PT NAMA"
		rest := strings.TrimSpace(strings.TrimPrefix(upper, "PT."))
		upper = "PT " + rest
	case upper == "PT" || upper == "PT.":
		// Hanya "PT" saja tanpa nama perusahaan
		return "", ErrInvalidCompanyName
	default:
		upper = "PT " + upper
	}

	return upper, nil
}
