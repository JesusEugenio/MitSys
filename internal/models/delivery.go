package models

type Order struct {
	ID             int
	DeliveryStatus string
	Sale           Sale
	User           *User //Al asignar un pedido puede que aun no tenga repartidor
}
