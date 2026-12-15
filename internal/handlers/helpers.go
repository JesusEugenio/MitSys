package handlers

import (
	"net/http"

	"github.com/JesusEugenio/MitSys/internal/auth"
)

func generateData(data map[string]any, r *http.Request) map[string]any {

	if data == nil {
		data = make(map[string]any)
	}

	data["userName"] = r.Context().Value(auth.UserNameKey)
	data["roleAdministrator"] = r.Context().Value(auth.UserIsAdminKey)
	data["roleDelivery"] = r.Context().Value(auth.UserIsDeliveryKey)
	data["roleCashier"] = r.Context().Value(auth.UserIsCashierKey)
	return data
}
