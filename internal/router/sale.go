package router

import (
	"github.com/go-chi/chi/v5"
)

func (s *Server) saleRoutes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", s.saleHandler.ListSales)
	r.Get("/{id}", s.saleHandler.GetSaleByID)

	r.Route("/new", func(r chi.Router) {
		r.Get("/", s.saleHandler.CreateSaleForm)
		r.Post("/", s.saleHandler.CreateSale)
	})

	r.Route("/update", func(r chi.Router) {
		r.Get("/{id}", s.saleHandler.UpdateSaleForm)
		r.Put("/{id}", s.saleHandler.UpdateSale)
	})

	r.Route("/delete", func(r chi.Router) {
		r.Delete("/{id}", s.saleHandler.CancelSale)
	})

	return r
}