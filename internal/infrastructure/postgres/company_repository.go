package postgres

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"strings"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CompanyRepository implements domain.CompanyRepository using PostgreSQL via pgxpool.
type CompanyRepository struct {
	pool *pgxpool.Pool
}

var _ domain.CompanyRepository = (*CompanyRepository)(nil)

// NewCompanyRepository creates a new CompanyRepository instance.
func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// Save persists a Company entity to the companies table and populates its generated CompanyID.
func (r *CompanyRepository) Save(ctx context.Context, company *domain.Company) error {
	query := `
		INSERT INTO companies (company_name)
		VALUES ($1)
		RETURNING company_id
	`

	err := r.pool.QueryRow(ctx, query, company.CompanyName).Scan(&company.CompanyID)
	if err != nil {
		return fmt.Errorf("postgres save company error: %w", err)
	}

	return nil
}

func (r *CompanyRepository) FindAll(ctx context.Context, filter *domain.CompanyFilter) ([]*domain.Company, error) {
	var (
		args     []any
		query    = `SELECT company_id, company_name FROM companies`
		orderDir = "ASC"
		limit    = 10
		offset   = 0
	)

	if filter != nil {
		if search := strings.TrimSpace(filter.CompanyFilter.Search); search != "" {
			query += fmt.Sprintf(" WHERE company_name ILIKE $%d", len(args)+1)
			args = append(args, "%"+search+"%")
		}

		if strings.EqualFold(strings.TrimSpace(string(filter.CompanyFilter.Order)), "desc") {
			orderDir = "DESC"
		}

		if filter.CompanyFilter.Limit > 0 {
			limit = filter.CompanyFilter.Limit
		}
		if filter.CompanyFilter.Offset > 0 {
			offset = filter.CompanyFilter.Offset
		}
	}

	query += fmt.Sprintf(
		" ORDER BY company_name %s LIMIT $%d OFFSET $%d",
		orderDir,
		len(args)+1,
		len(args)+2,
	)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres find all companies error: %w", err)
	}
	defer rows.Close()

	companies := make([]*domain.Company, 0)
	for rows.Next() {
		var company domain.Company
		if err := rows.Scan(&company.CompanyID, &company.CompanyName); err != nil {
			return nil, fmt.Errorf("postgres scan company error: %w", err)
		}
		companies = append(companies, &company)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows error: %w", err)
	}

	return companies, nil
}
func (r *CompanyRepository) FindByCompanyID(ctx context.Context, companyID uuid.UUID) (*domain.Company, error) {
	query := `
		SELECT company_id, company_name
		FROM companies
		WHERE company_id = $1
		LIMIT 1
	`
	var company domain.Company
	err := r.pool.QueryRow(ctx, query, companyID).Scan(&company.CompanyID, &company.CompanyName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCompanyNotFound
		}
		return nil, fmt.Errorf("postgres find company by id error: %w", err)
	}
	return &company, nil
}

func (r *CompanyRepository) ExistsCompanyByID(ctx context.Context, companyID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM companies WHERE company_id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, companyID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil

}
func (r *CompanyRepository) ExistsCompanyByName(ctx context.Context, company *domain.Company) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM companies WHERE company_name = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, company.CompanyName).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
