package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/JesusEugenio/MitSys/internal/htmx"
	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
)

type UsersHandler struct {
	Service service.UsersService
	Tmpl    tmpls.Cache
	Logger  *slog.Logger
}

func NewUsersHandler(service service.UsersService, tmpl tmpls.Cache, logger *slog.Logger) *UsersHandler {
	return &UsersHandler{Service: service, Tmpl: tmpl, Logger: logger}
}

func (h *UsersHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error reading the form", http.StatusBadRequest)
		return
	}

	var user models.User

	email := strings.ToLower(strings.TrimSpace(r.Form.Get("email")))
	fullName := strings.TrimSpace(r.Form.Get("full_name"))
	password := r.Form.Get("password")
	verifyPassword := r.Form.Get("verify_password")

	switch {
	case email == "" || fullName == "" || password == "" || verifyPassword == "":
		http.Error(w, "please completes all inputs", http.StatusBadRequest)
		return
	case verifyPassword != password:
		http.Error(w, "password do not match", http.StatusBadRequest)
		return
	}

	user.Email = email
	user.FullName = fullName
	user.Password = password

	err = h.Service.CreateUser(r.Context(), user)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrPasswordTooShort):
			http.Error(w, "password too short, please put more than 8 chars", http.StatusBadRequest)
		case errors.Is(err, service.ErrPasswordTooLong):
			http.Error(w, "password too long, please put less than that", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidEmail):
			http.Error(w, "invalid email, please put a correct format", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to create a user", "err", err)
			http.Error(w, "error creating user in server", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "user created correctly", "email", user.Email)
	htmx.Redirect(w, r, "/users")
}

func (h *UsersHandler) CreateUserForm(w http.ResponseWriter, r *http.Request) {
	h.Logger.InfoContext(r.Context(), "get in create user form")
	h.Tmpl.Render(w, r, "users/new.html", nil)
}
