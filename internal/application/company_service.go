package application

import (
	"context"
	"errors"
	"log/slog"
	"pr-management-system/internal/domain"
	"strings"
	"uuid"
)

type CompanyCommand struct {
	CompanyName string
}
type CompanyService struct {
	logger      *slog.Logger
	companyRepo domain.CompanyRepository
}

func NewServiceCompany(companyRepo domain.CompanyRepository, logger *slog.Logger) *CompanyService {
	return &CompanyService{
		companyRepo: companyRepo,
		logger:      logger,
	}
}

func (s *CompanyService) FindAllCompanies(ctx context.Context, filter *domain.CompanyFilter) ([]*domain.Company, error) {

	//pemanggilan validate and normalize method filter
	filter.Normalize()
	err := filter.Validate()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to find all companies", "error", "invalid query")
		return nil, err
	}

	companiesData, err := s.companyRepo.FindAll(ctx, filter)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to find all companies", "error", err)
		return nil, err
	}
	s.logger.InfoContext(ctx, "success find all companies", "count", len(companiesData))
	return companiesData, nil
}

func (s *CompanyService) CreateNewCompany(ctx context.Context, cmd CompanyCommand) (*domain.Company, error) {
	name := strings.TrimSpace(cmd.CompanyName)
	if name == "" {
		s.logger.ErrorContext(ctx, "failed to create a company: company name is empty")
		return nil, domain.ErrInvalidCompanyName
	}

	company, err := domain.NewCompany(name)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to create a company object", "error", err)
		return nil, err
	}

	isExistCompany, err := s.companyRepo.ExistsCompanyByName(ctx, company)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to check existing company name", "company_name", company.CompanyName, "error", err)
		return nil, err
	}
	if isExistCompany {
		s.logger.ErrorContext(ctx, "company already exists", "company_name", company.CompanyName)
		return nil, domain.ErrCompanyAlreadyExists
	}

	if err := s.companyRepo.Save(ctx, company); err != nil {
		s.logger.ErrorContext(ctx, "failed to save company to database", "company_name", company.CompanyName, "error", err)
		return nil, err
	}

	s.logger.InfoContext(ctx, "success create a company", "company_id", company.CompanyID, "company_name", company.CompanyName)
	return company, nil
}
func (s *CompanyService) FindCompanyByID(ctx context.Context, companyID uuid.UUID) (*domain.Company, error) {
	companyData, err := s.companyRepo.FindByCompanyID(ctx, companyID)
	if err != nil {
		if errors.Is(err, domain.ErrCompanyNotFound) {
			s.logger.ErrorContext(ctx, "failed to read data, no rows match to company_id", "company_id", companyID, "error", err)
			return nil, err
		}
		s.logger.ErrorContext(ctx, "failed to read company_id", "company_id", companyID, "error", err)
		return nil, err
	}
	return companyData, nil
}
