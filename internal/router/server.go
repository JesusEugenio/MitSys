package router

import (
	"net/http"
	"time"

	"github.com/JesusEugenio/MitSys/internal/auth"
	"github.com/JesusEugenio/MitSys/internal/handlers"
	"github.com/JesusEugenio/MitSys/ui"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	router               *chi.Mux
	homeHandler          *handlers.HomeHandler
	inventoryHandler     *handlers.InventoryHandler
	saleHandler          *handlers.SaleHandler
	customerHandler      *handlers.CustomerHandler
	deliveryOrderHandler *handlers.DeliveryOrderHandler
	usersHandler         *handlers.UsersHandler
	AuthHandler          *handlers.AuthHandler
}

func NewServer(homeH *handlers.HomeHandler, invH *handlers.InventoryHandler, saleH *handlers.SaleHandler, cusH *handlers.CustomerHandler, delH *handlers.DeliveryOrderHandler, usersH *handlers.UsersHandler, authH *handlers.AuthHandler) *Server {
	return &Server{
		router:               chi.NewRouter(),
		homeHandler:          homeH,
		inventoryHandler:     invH,
		saleHandler:          saleH,
		customerHandler:      cusH,
		deliveryOrderHandler: delH,
		usersHandler:         usersH,
		AuthHandler:          authH,
	}
}

func (s *Server) Setup() *chi.Mux {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	s.router.Use(middleware.Compress(5))
	s.router.Use(middleware.Timeout(60 * time.Second))

	s.router.Handle("/static/*", http.FileServer(http.FS(ui.Embed)))

	s.router.Post("/login", s.AuthHandler.Login)
	s.router.Get("/login", s.AuthHandler.LoginForm)
	s.router.Post("/logout", s.AuthHandler.Logout)

	s.router.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)

		r.Get("/", s.homeHandler.Home)
		r.Mount("/delivery", s.deliveryOrderRoutes())
		r.Group(func(r chi.Router){
			r.Use(auth.RequireRole(auth.UserIsAdminKey))
			r.Mount("/users", s.UsersRoutes())
		})	

		r.Group(func(r chi.Router){
			r.Use(auth.RequireRole(auth.UserIsAdminKey, auth.UserIsCashierKey))
			r.Mount("/inventory", s.inventoryRoutes())
			r.Mount("/sale", s.saleRoutes())
			r.Mount("/customers", s.customerRoutes())
		})
	})
	return s.router
}
