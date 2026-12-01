package models

type Order struct {
	ID             int
	DeliveryStatus bool
	Sale           Sale
	User           User
}
