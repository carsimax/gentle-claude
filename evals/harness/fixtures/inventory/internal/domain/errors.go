package domain

import "errors"

var (
	ErrInvalidMoney      = errors.New("invalid money amount")
	ErrInvalidSKU        = errors.New("invalid SKU")
	ErrInvalidWarehouse  = errors.New("invalid warehouse")
	ErrInvalidKind       = errors.New("invalid movement kind")
	ErrInvalidQty        = errors.New("invalid quantity")
	ErrInvalidProduct    = errors.New("invalid product")
	ErrUnknownProduct    = errors.New("unknown product")
	ErrUnknownWarehouse  = errors.New("unknown warehouse")
	ErrInsufficientStock = errors.New("insufficient stock")
)
