package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/JesusEugenio/MitSys/internal/htmx"
	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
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

func (h *UsersHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.Service.SearchAllUsers(r.Context())
	if err != nil {
		h.Logger.ErrorContext(r.Context(), "failed get list of users", "err", err)
		http.Error(w, "error get users", http.StatusInternalServerError)
		return
	}
	h.Logger.InfoContext(r.Context(), "get in users list")
	h.Tmpl.Render(w, r, "users/list.html", users)
}

func (h *UsersHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error reading the form", http.StatusBadRequest)
		return
	}
	var user models.User
	idStr := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.Form.Get("email")))
	fullName := strings.TrimSpace(r.Form.Get("full_name"))
	isAdmin := r.FormValue("is_admin") != ""
	isCashier := r.FormValue("is_cashier") != ""
	isDelivery := r.FormValue("is_delivery") != ""

	if email == "" || fullName == "" {
		http.Error(w, "please completes all inputs", http.StatusBadRequest)
		return
	}

	user.ID = id
	user.Email = email
	user.FullName = fullName
	user.IsAdmin = isAdmin
	user.IsCashier = isCashier
	user.IsDelivery = isDelivery

	err = h.Service.UpdateUser(r.Context(), user)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidEmail):
			http.Error(w, "invalid email, please put a correct format", http.StatusBadRequest)
		case errors.Is(err, service.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to create a user", "err", err)
			http.Error(w, "error creating user in server", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "user updated correctly", "id", user.ID, "email", user.Email, "full name", user.FullName)
	htmx.Redirect(w, r, "/users")
}

func (h *UsersHandler) UpdateUserForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error reading the form", http.StatusBadRequest)
		return
	}
	idStr := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}

	user, err := h.Service.SearchUserByID(r.Context(), id)
	if err != nil {

		switch {
		case errors.Is(err, service.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to get user by id", "id", id, "err", err)
			http.Error(w, "error creating user in server", http.StatusInternalServerError)
		}
		return
	}
	

	h.Logger.InfoContext(r.Context(), "get in user form")
	h.Tmpl.Render(w, r, "users/update.html", user)
}
