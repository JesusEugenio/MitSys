package router

import "github.com/go-chi/chi/v5"

func (s *Server) UsersRoutes() chi.Router {
	r := chi.NewRouter()

	r.Route("/new", func(r chi.Router) {
		r.Get("/", s.usersHandler.CreateUserForm)
		r.Post("/", s.usersHandler.CreateUser)
	})

	return r
}
