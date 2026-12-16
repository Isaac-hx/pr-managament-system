package postgres

import (
	"context"
	"errors"
	"fmt"
	"pr-management-system/internal/domain"
	"uuid"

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
