package models

type Order struct {
	ID         int
	Status     bool
	SaleId     *int
	DeliveryId *int
}
