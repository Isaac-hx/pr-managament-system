package domain

import (
	"html"
	"strings"

	"github.com/google/uuid"
)

// Struct object for company data
type Company struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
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
		if rest == "" {
			return "", ErrInvalidCompanyName
		}
		upper = "PT " + rest
	case upper == "PT" || upper == "PT.":
		// Hanya "PT" saja tanpa nama perusahaan
		return "", ErrInvalidCompanyName
	default:
		upper = "PT " + upper
	}

	return html.EscapeString(upper), nil
}

//type object of company filter

type CompanyFilter struct {
	CompanyFilter *Filter
}

func NewCompanyFilter(companyFilter *Filter) *CompanyFilter {
	return &CompanyFilter{
		CompanyFilter: companyFilter,
	}
}
