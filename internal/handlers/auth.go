package handlers

import (
	"errors"
	"net/http"

	"github.com/JesusEugenio/MitSys/internal/auth"
	"github.com/JesusEugenio/MitSys/internal/htmx"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/gorilla/sessions"
)

type AuthHandler struct {
	Service service.AuthService
	Session *sessions.CookieStore
	Tmpl    tmpls.Cache
}

func NewAuthHandler(service service.AuthService, session *sessions.CookieStore, t tmpls.Cache) *AuthHandler {
	return &AuthHandler{Service: service, Session: session, Tmpl: t}
}

func (h *AuthHandler) LoginForm(w http.ResponseWriter, r *http.Request) {
	h.Tmpl.Render(w, r, "auth/login.html", nil)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	email := r.Form.Get("email")
	password := r.Form.Get("password")

	if email == "" || password == "" {
		http.Error(w, "email and password are obligatory", http.StatusBadRequest)
		return
	}

	user, err := h.Service.Authenticate(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	mitsysSession, _ := h.Session.Get(r, "mitsys-session")

	mitsysSession.Values[auth.AuthKey] = true
	mitsysSession.Values[auth.UserIDKey] = user.ID
	mitsysSession.Values[auth.UserNameKey] = user.FullName
	mitsysSession.Values[auth.UserIsAdminKey] = user.IsAdmin
	mitsysSession.Values[auth.UserIsCashierKey] = user.IsCashier
	mitsysSession.Values[auth.UserIsDeliveryKey] = user.IsDelivery

	if err = mitsysSession.Save(r, w); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	htmx.Redirect(w, r, "/inventory/new")
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	mitsysSession, _ := h.Session.Get(r, "mitsys-session")
	mitsysSession.Options.MaxAge = -1

	if err := mitsysSession.Save(r, w); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	htmx.Redirect(w, r, "/login")
}
