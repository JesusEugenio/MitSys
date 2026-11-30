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
	customerHandler  *handlers.CustomerHandler
}

func NewServer(invH *handlers.InventoryHandler, cusH *handlers.CustomerHandler) *Server {
	return &Server{
		router:           chi.NewRouter(),
		inventoryHandler: invH,
		customerHandler:  cusH,
	}
}

func (s *Server) Setup() *chi.Mux {

	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	s.router.Use(middleware.Compress(5))
	s.router.Use(middleware.Timeout(60 * time.Second))

	s.router.Mount("/inventory", s.inventoryRoutes())
	s.router.Mount("/customers", s.customerRoutes())

	return s.router
}
