package router

import (
	"github.com/go-chi/chi/v5"
)

func (s *Server) deliveryOrderRoutes() chi.Router {
	r := chi.NewRouter()

	r.Route("/", func(r chi.Router) {
		r.Get("/", s.deliveryOrderHandler.ListDeliveryOrder)
		r.Get("/{id}", s.deliveryOrderHandler.SearchDeliveryOrder)
	})

	r.Route("/new", func(r chi.Router) {
		r.Get("/", s.deliveryOrderHandler.CreateDeliveryOrderForm)
		r.Post("/", s.deliveryOrderHandler.CreateDeliveryOrder)
	})

	r.Route("/update", func(r chi.Router) {
		r.Get("/{id}", s.deliveryOrderHandler.UpdateDeliveryOrderForm)
		r.Put("/{id}", s.deliveryOrderHandler.UpdateDeliveryOrder)
	})

	r.Route("/delete", func(r chi.Router) {
		r.Delete("/{id}", s.deliveryOrderHandler.CancelDeliveryOrder)
	})

	return r
}
