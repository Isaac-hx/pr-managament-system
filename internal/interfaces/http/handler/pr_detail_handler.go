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

type PRDetailHandler struct {
	logger          *slog.Logger
	prDetailService application.PRDetailService
}

func NewPRDetailHandler(prDetailService application.PRDetailService, logger *slog.Logger) *PRDetailHandler {
	return &PRDetailHandler{
		prDetailService: prDetailService,
		logger:          logger,
	}
}

// CreatePRBatch godoc
// @Summary      Create Purchase Request Details in Batch
// @Description  Create multiple purchase request detail items in a single batch
// @Tags         PurchaseRequestDetails
// @Accept       json
// @Produce      json
// @Param        request body []dto.PRDetailRequest true "Create PR details batch request"
// @Success      201  {object}  response.Response{data=[]dto.PRDetailResponse}
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/pr-detail/batch [post]
func (h *PRDetailHandler) CreatePRBatch(w http.ResponseWriter, r *http.Request) {
	var req []dto.PRDetailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON_BODY", "Request body contains invalid JSON", err.Error())
		return
	}

	cmds := make([]application.PRDetailCommand, 0, len(req))
	for i, item := range req {
		price, err := decimal.NewFromString(item.PriceItem)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", fmt.Sprintf("invalid price_item at index %d", i), err.Error())
			return
		}

		cmds = append(cmds, application.PRDetailCommand{
			PRID:        item.PRID,
			ItemName:    item.ItemName,
			Description: item.Description,
			Quantity:    item.Quantity,
			PriceItem:   &price,
			UserReq:     item.UserReq,
		})
	}

	prDetails, err := h.prDetailService.InsertBatchPR(r.Context(), cmds)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := make([]dto.PRDetailResponse, 0, len(prDetails))
	for _, detail := range prDetails {
		res = append(res, dto.PRDetailResponse{
			PRDetailID:  detail.PRDetailID,
			PRID:        detail.PRID,
			ItemName:    detail.ItemName,
			Quantity:    detail.Quantity,
			Description: detail.Description,
			PriceItem:   detail.PriceItem,
			UserReq:     detail.UserReq,
		})
	}

	response.Success(w, http.StatusCreated, "Purchase request details created successfully", res)
}
