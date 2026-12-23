package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"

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
		ApproverID:  req.ApproverID,
		Description: req.Description,
	}, detailCmds)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.PRResponse{
		PRID:        prEntity.PRID,
		CompanyID:   prEntity.CompanyID,
		RequesterID: prEntity.RequesterID,
		ApproverID:  prEntity.ApproverID,
		Description: prEntity.Description,
		CreatedAt:   prEntity.CreatedAt,
		UpdatedAt:   prEntity.UpdatedAt,
	}

	response.Success(w, http.StatusCreated, "Purchase request created successfully", res)
}
