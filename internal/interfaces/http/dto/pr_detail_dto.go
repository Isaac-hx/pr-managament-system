package dto

import (
	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PRDetailRequest struct {
	PRID        uuid.UUID `json:"pr_id" example:"12dqr-1341sd-21321d" binding:"required"`
	ItemName    string    `json:"item_name" example:"PC-Rakitan" binding:"required"`
	Quantity    int       `json:"quantity" example:"2" binding:"required"`
	Description string    `json:"description" example:"Untuk admin baru kandang" binding:"required"`
	PriceItem   string    `json:"price_item,omitempty" example:"10000"`
	UserReq     string    `json:"user_req" example:"DIMAS - IT GADING" binding:"required"`
}

type PRDetailResponse struct {
	PRDetailID  uuid.UUID        `json:"pr_detail_id" validate:"required"`
	PRID        uuid.UUID        `json:"pr_id" example:"12dqr-1341sd-21321d" validate:"required"`
	ItemName    string           `json:"item_name" example:"PC-Rakitan" validate:"required"`
	Quantity    int              `json:"quantity" example:"2" validate:"required"`
	Description string           `json:"description" example:"Untuk admin baru kandang" validate:"required"`
	PriceItem   *decimal.Decimal `json:"price_item,omitempty" example:"10000" swaggertype:"string"`
	UserReq     string           `json:"user_req" example:"DIMAS - IT GADING" validate:"required"`
}
