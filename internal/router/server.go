package router

import (
	"time"

	"github.com/JesusEugenio/MitSys/internal/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	router           *chi.Mux
	inventoryHandler *handlers.InventoryHandler
	saleHandler      *handlers.SaleHandler
	customerHandler  *handlers.CustomerHandler
}

func NewServer(invH *handlers.InventoryHandler, saleH *handlers.SaleHandler, cusH *handlers.CustomerHandler) *Server {
	return &Server{
		router:           chi.NewRouter(),
		inventoryHandler: invH,
		saleHandler:      saleH,
		customerHandler:  cusH,
	}
}

func (s *Server) Setup() *chi.Mux {

	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	s.router.Use(middleware.Compress(5))
	s.router.Use(middleware.Timeout(60 * time.Second))

	s.router.Mount("/inventory", s.inventoryRoutes())
	s.router.Mount("/sale", s.saleRoutes())
	s.router.Mount("/customers", s.customerRoutes())

	return s.router
}