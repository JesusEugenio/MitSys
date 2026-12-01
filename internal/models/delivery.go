package models

type Order struct {
<<<<<<< HEAD
	ID         int
	Status     string
	SaleId     *int
	DeliveryId *int
=======
	ID             int
	DeliveryStatus bool
	Sale           Sale
	User           User
>>>>>>> develop
}
