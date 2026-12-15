package auth

import (
	"context"
	"net/http"

	"github.com/JesusEugenio/MitSys/internal/htmx"
)

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := SessionStore.Get(r, "mitsys-session")
		if err != nil {
			htmx.Redirect(w, r, "/login")
			return
		}

		authenticated, ok := session.Values[AuthKey].(bool)
		if !ok || !authenticated {
			htmx.Redirect(w, r, "/login")
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx,UserIDKey,session.Values[UserIDKey])
		ctx = context.WithValue(ctx,UserNameKey,session.Values[UserNameKey])
		ctx = context.WithValue(ctx,UserIsAdminKey,session.Values[UserIsAdminKey])
		ctx = context.WithValue(ctx,UserIsCashierKey,session.Values[UserIsCashierKey])
		ctx = context.WithValue(ctx,UserIsDeliveryKey,session.Values[UserIsDeliveryKey])
		next.ServeHTTP(w, r)
	})
}

func RequireRole(roleKeys ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, err := SessionStore.Get(r, "mitsys-session")
			if err != nil {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			for _, roleKey := range roleKeys {
				if hasRole, ok := session.Values[roleKey].(bool); ok && hasRole {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, "no tienes permisos para acceder a este recurso", http.StatusForbidden)
		})
	}
}
