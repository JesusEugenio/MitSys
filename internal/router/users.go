package router

import "github.com/go-chi/chi/v5"

func (s *Server) UsersRoutes() chi.Router {
	r := chi.NewRouter()

	r.Route("/new", func(r chi.Router) {
		r.Get("/", s.usersHandler.CreateUserForm)
		r.Post("/", s.usersHandler.CreateUser)
	})

	r.Route("/update", func(r chi.Router) {
		r.Get("/{id}", s.usersHandler.UpdateUserForm)
		r.Post("/{id}", s.usersHandler.UpdateUser)
	})

	r.Get("/", s.usersHandler.GetAllUsers)

	return r
}
