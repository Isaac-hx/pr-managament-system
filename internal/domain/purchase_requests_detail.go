package domain

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PurchaseRequestsDetail struct {
	PrReqID   uuid.UUID        `json:"pr_req_id"`
	PrID      uuid.UUID        `json:"pr_id"`
	ItemName  string           `json:"item_name"`
	Quantity  int              `json:"quantity"`
	UserReq   string           `json:"user_req"`
	PriceItem *decimal.Decimal `json:"price_item"`
	CreatedAt time.Time        `json:"created_at"`
}

func ValidateQuantity(quantity int) error {
	if quantity < 0 {
		return ErrInvalidQuantity
	}
	return nil
}

func ValidatePrice(priceItem *decimal.Decimal) error {
	if priceItem.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPrice
	}
	return nil
}
