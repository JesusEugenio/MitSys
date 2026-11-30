package router

import (
	"github.com/go-chi/chi/v5"
)

func (s *Server) customerRoutes() chi.Router {
	r := chi.NewRouter()

	r.Route("/", func(r chi.Router) {
		r.Get("/", s.customerHandler.ListCustomers)
		r.Get("/{id}", s.customerHandler.GetCustomerByID)
	})

	r.Route("/new", func(r chi.Router) {
		r.Get("/", s.customerHandler.CreateCustomerForm)
		r.Post("/", s.customerHandler.CreateCustomer)
	})

	r.Route("/update", func(r chi.Router) {
		r.Get("/{id}", s.customerHandler.UpdateCustomerForm)
		r.Put("/{id}", s.customerHandler.UpdateCustomer)
	})

	r.Route("/delete", func(r chi.Router) {
		r.Delete("/{id}", s.customerHandler.DeleteCustomer)
	})

	return r
}
