package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/domain"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"
	"strconv"

	"github.com/google/uuid"
)

type CompanyHandler struct {
	CompanyService application.CompanyService
	logger         *slog.Logger
}

func NewCompanyHandler(companyService application.CompanyService, logger *slog.Logger) *CompanyHandler {
	return &CompanyHandler{
		CompanyService: companyService,
		logger:         logger,
	}
}

// Create Company godoc
// @Summary      Create a Company
// @Description  Create a new company name
// @Tags         Companies
// @Accept       json
// @Produce      json
// @Param        request body dto.CompanyRequest true "Create a company request"
// @Success      201  {object}  response.Response{data=dto.CompanyResponse}
// @Failure      400  {object}  response.Response
// @Failure      409  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/company [post]
func (h *CompanyHandler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	var req dto.CompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON_BODY", "Request body contains invalid JSON", err.Error())
		return
	}

	newCompanyName, err := req.Validate()
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error(), nil)
		return
	}

	cmd := application.CompanyCommand{
		CompanyName: newCompanyName,
	}

	companyEntity, err := h.CompanyService.CreateNewCompany(r.Context(), cmd)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.CompanyResponse{
		CompanyID:   companyEntity.CompanyID,
		CompanyName: companyEntity.CompanyName,
	}

	response.Success(w, http.StatusCreated, "Company Name created successfully", res)
}

// FindCompanyByID godoc
// @Summary      Find Company By ID
// @Description  Find Company By ID
// @Tags         Companies
// @Accept       json
// @Produce      json
// @Param        company_id  path      string  true  "Company ID (UUID)"
// @Success      200  {object}  response.Response{data=dto.CompanyResponse}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/company/{company_id} [get]
func (h *CompanyHandler) FindCompanyByID(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("company_id")
	companyID, err := uuid.Parse(rawID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_PATH", "invalid company_id format", nil)
		return
	}

	companyData, err := h.CompanyService.FindCompanyByID(r.Context(), companyID)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	response.Success(w, http.StatusOK, "Company has found", companyData)
}

// FindAllCompanies godoc
// @Summary      Find All Companies
// @Description  Find All Companies
// @Tags         Companies
// @Accept       json
// @Produce      json
// @Param        page    query     int  false  "Page number"
// @Param        limit   query     int  false  "Number of items per page"
// @Param        order   query     string  false  "Order by field"
// @Param        search  query     string  false  "Search term"
// @Success      200  {object}  response.Response{data=[]dto.CompanyResponse}
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/company [get]
func (h *CompanyHandler) FindAllCompanies(w http.ResponseWriter, r *http.Request) {
	page := r.URL.Query().Get("page")
	limit := r.URL.Query().Get("limit")
	order := r.URL.Query().Get("order")
	search := r.URL.Query().Get("search")

	pageToInt, err := strconv.Atoi(page)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_QUERY", "invalid page format", nil)
		return
	}
	limitToInt, err := strconv.Atoi(limit)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_QUERY", "invalid limit format", nil)
		return
	}
	filter := domain.NewFilter(search, limitToInt, pageToInt, order)
	filter.Normalize()
	companyFilter := domain.NewCompanyFilter(filter)
	companyData, err := h.CompanyService.FindAllCompanies(r.Context(), companyFilter)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	response.Success(w, http.StatusOK, "Company has found", companyData)
}
