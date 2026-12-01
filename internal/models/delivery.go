package models

type Order struct {
	ID         int
	Status     string
	SaleId     *int
	DeliveryId *int
}
