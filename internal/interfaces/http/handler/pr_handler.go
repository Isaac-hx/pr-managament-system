package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/domain"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"
	"strconv"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PRHandler struct {
	logger    *slog.Logger
	prService *application.PRService
}

func NewPRHandler(prService *application.PRService, logger *slog.Logger) *PRHandler {
	return &PRHandler{
		prService: prService,
		logger:    logger,
	}
}

// CreatePR godoc
// @Summary      Create a Purchase Request
// @Description  Create a purchase request with its detail items
// @Tags         Purchase Requests
// @Accept       json
// @Produce      json
// @Param        request body dto.PRRequest true "Create a purchase request"
// @Success      201  {object}  response.Response{data=dto.PRResponse}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/purchase-request [post]
func (h *PRHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req dto.PRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON_BODY", "Request body contains invalid JSON", err.Error())
		return
	}

	detailCmds := make([]application.PRDetailCommand, 0, len(req.Details))
	for i, detail := range req.Details {
		price, err := decimal.NewFromString(detail.PriceItem)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", fmt.Sprintf("invalid price_item at index %d", i), err.Error())
			return
		}

		detailCmds = append(detailCmds, application.PRDetailCommand{
			ItemName:    detail.ItemName,
			Description: detail.Description,
			Quantity:    detail.Quantity,
			PriceItem:   &price,
			UserReq:     detail.UserReq,
		})
	}

	prEntity, err := h.prService.CreatePurchaseRequest(r.Context(), application.PRCommand{
		CompanyID:   req.CompanyID,
		RequesterID: req.RequesterID,
		ReviewerID:  req.ReviewerID,
		ApproverID:  req.ApproverID,
		Description: req.Description,
		StatusPR:    domain.StatusPR(req.StatusPR),
	}, detailCmds)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.PRResponse{
		PRID:        prEntity.PRID,
		CompanyID:   prEntity.CompanyID,
		RequesterID: prEntity.RequesterID,
		ReviewerID:  prEntity.ReviewerID,
		ApproverID:  prEntity.ApproverID,
		Description: prEntity.Description,
		StatusPR:    string(prEntity.StatusPR),
		CreatedAt:   prEntity.CreatedAt,
		UpdatedAt:   prEntity.UpdatedAt,
	}

	response.Success(w, http.StatusCreated, "Purchase request created successfully", res)
}

// FetchAllPR godoc
// @Summary      Find All PRs
// @Description  Find All PRs
// @Tags         Purchase Requests
// @Accept       json
// @Produce      json
// @Param        page    query     int     false  "Page number"
// @Param        limit   query     int     false  "Number of items per page"
// @Param        order   query     string  false  "Order by field"
// @Param        search  query     string  false  "Search term"
// @Param        status_pr    query     string  false  "Filter by status_pr (requested, delivered, cancelled)"
// @Success      200  {object}  response.Response{data=[]domain.PurchaseRequestListsItem}
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/purchase-request [get]
func (h *PRHandler) FetchAllPR(w http.ResponseWriter, r *http.Request) {
	page := r.URL.Query().Get("page")
	limit := r.URL.Query().Get("limit")
	order := r.URL.Query().Get("order")
	search := r.URL.Query().Get("search")
	statusPR := r.URL.Query().Get("status_pr")

	pageToInt := 0
	if page != "" {
		var err error
		pageToInt, err = strconv.Atoi(page)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_QUERY", "invalid page format", nil)
			return
		}
	}
	limitToInt := 0
	if limit != "" {
		var err error
		limitToInt, err = strconv.Atoi(limit)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_QUERY", "invalid limit format", nil)
			return
		}
	}
	filter := domain.NewFilter(search, limitToInt, pageToInt, order)
	filter.Normalize()
	prFilter := &domain.PRFilter{PRFilter: filter}
	if statusPR != "" {
		if err := domain.IsValidStatusPR(domain.StatusPR(statusPR)); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_QUERY", "invalid status_pr format", nil)
			return
		}
		prFilter.StatusPR = domain.StatusPR(statusPR)
	}

	prList, err := h.prService.FetchAllPurchaseRequests(r.Context(), prFilter)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase request fetch successfully", prList)

}
// FetchAllPRWithDetails godoc
// @Summary      Find Purchase Request By ID With Details
// @Description  Find a purchase request and its detail items by pr_id
// @Tags         Purchase Requests
// @Accept       json
// @Produce      json
// @Param        pr_id  path      string  true  "Purchase Request ID"
// @Success      200  {object}  response.Response{data=dto.PRWithDetail}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/purchase-request/{pr_id} [get]
func (h *PRHandler) FetchAllPRWithDetails(w http.ResponseWriter, r *http.Request) {
	prID := r.PathValue("pr_id")
	if prID == "" {
		response.Error(w, http.StatusBadRequest, "INVALID_PATH_VALUE", "invalid pr_id", nil)
		return
	}
	convPRID, err := uuid.Parse(prID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PATH_VALUE", "invalid pr_id", err)
		return
	}

	data, err := h.prService.FetchPurchaseRequestByPRID(r.Context(), convPRID)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}
	res := dto.PRWithDetail{
		PRResponse: dto.PRResponse{
			PRID:        data.PRData.PRID,
			CompanyID:   data.PRData.CompanyID,
			RequesterID: data.PRData.RequesterID,
			ReviewerID:  data.PRData.ReviewerID,
			ApproverID:  data.PRData.ApproverID,
			Description: data.PRData.Description,
			StatusPR:    string(data.PRData.StatusPR),
			CreatedAt:   data.PRData.CreatedAt,
			UpdatedAt:   data.PRData.UpdatedAt,
		},
		PRDetailsResponse: make([]dto.PRDetailResponse, 0, len(data.PRDetailsData)),
	}
	for _, detail := range data.PRDetailsData {
		res.PRDetailsResponse = append(res.PRDetailsResponse, dto.PRDetailResponse{
			PRDetailID:  detail.PRDetailID,
			PRID:        detail.PRID,
			ItemName:    detail.ItemName,
			Quantity:    detail.Quantity,
			Description: detail.Description,
			PriceItem:   detail.PriceItem,
			UserReq:     detail.UserReq,
		})
	}
	response.Success(w, http.StatusOK, "Sucessfully fetch data purchase request by pr_id", res)
}
