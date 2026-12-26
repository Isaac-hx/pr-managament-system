package domain

import (
	"regexp"
	"strings"
)

// escape symbol
var escapeSymbol = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)

type Filter struct {
	Search string
	Limit  int
	Page   int
	Offset int
	Order  string
}

func NewFilter(search string, limit, page int, order string) *Filter {
	return &Filter{
		Search: search,
		Limit:  limit,
		Page:   page,
		Order:  order,
	}
}

// Normalize mengatur nilai default, batas maksimal, dan pembersihan string.
func (f *Filter) Normalize() {

	//cut all blank space in search
	f.Search = strings.TrimSpace(f.Search)
	//sanitize input search: clear values that contain unsupported symbols
	if f.Search != "" && !escapeSymbol.MatchString(f.Search) {
		f.Search = ""
	}
	if f.Order != "asc" && f.Order != "desc" {
		f.Order = "asc"
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = 10
	}
	if f.Limit > 100 {
		f.Limit = 100
	}

	// Hitung Offset SETELAH Page dan Limit dipastikan valid (>= 1)
	f.Offset = (f.Page - 1) * f.Limit
}
