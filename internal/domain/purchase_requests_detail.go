package domain

import (
	"html"
	"time"

	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PurchaseRequestDetail struct {
	PRDetailID  uuid.UUID        `json:"pr_req_id"`
	PRID        uuid.UUID        `json:"pr_id"`
	Description string           `json:"description"`
	ItemName    string           `json:"item_name"`
	Quantity    int              `json:"quantity"`
	UserReq     string           `json:"user_req"`
	PriceItem   *decimal.Decimal `json:"price_item"`
	CreatedAt   time.Time        `json:"created_at"`
}

func NewPurchaseRequestDetail(prID uuid.UUID, description string, itemName string, quantity int, priceItem *decimal.Decimal, userReq string) (*PurchaseRequestDetail, error) {
	itemNameSafe := html.EscapeString(itemName)
	descriptionSafe := html.EscapeString(description)
	useReqSafe := html.EscapeString(userReq)
	if err := ValidateQuantity(quantity); err != nil {
		return nil, err
	}
	if err := ValidatePrice(priceItem); err != nil {
		return nil, err
	}

	return &PurchaseRequestDetail{
		PRID:        prID,
		ItemName:    itemNameSafe,
		Description: descriptionSafe,

		Quantity:  quantity,
		PriceItem: priceItem,
		UserReq:   useReqSafe,
	}, nil
}

func ValidateQuantity(quantity int) error {
	if quantity < 0 {
		return ErrInvalidQuantity
	}
	return nil
}

func ValidatePrice(priceItem *decimal.Decimal) error {
	if priceItem == nil || priceItem.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPrice
	}
	return nil
}
