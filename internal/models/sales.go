package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Sale struct {
	ID           int
	TotalAmount  decimal.Decimal
	CreatedAt    time.Time
	Status       string
	SaleType     string
	User         User
	Customer     Customer
	SaleProducts []SaleProduct
}

type SaleProduct struct {
	Product    Product
	WeightSold decimal.Decimal
	UnitPrice  decimal.Decimal
}
