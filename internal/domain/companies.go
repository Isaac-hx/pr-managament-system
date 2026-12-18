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
func NewCompanyFilter(search, order string, limit, page int) *CompanyFilter {
	return &CompanyFilter{
		Search: search,
		Order:  order,
		Limit:  limit,
		Page:   page}

}

// Normalize mengatur nilai default, batas maksimal, dan pembersihan string.
func (cf *CompanyFilter) Normalize() {
	cf.Search = strings.TrimSpace(cf.Search)
	cf.Order = strings.ToLower(strings.TrimSpace(cf.Order))

	if cf.Order == "" {
		cf.Order = "asc"
	}
	if cf.Page <= 0 {
		cf.Page = 1
	}
	if cf.Limit <= 0 {
		cf.Limit = 10
	}
	if cf.Limit > 100 {
		cf.Limit = 100
	}

	// Hitung Offset SETELAH Page dan Limit dipastikan valid (>= 1)
	cf.Offset = (cf.Page - 1) * cf.Limit
}

// Validate hanya mengecek aturan yang tidak bisa diperbaiki otomatis.
func (cf *CompanyFilter) Validate() error {
	if escapeSymbol.MatchString(cf.Search) {
		return ErrInvalidCompanyFilter
	}
	if cf.Order != "asc" && cf.Order != "desc" {
		return ErrInvalidCompanyFilter
	}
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
