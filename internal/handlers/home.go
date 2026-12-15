package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/JesusEugenio/MitSys/internal/auth"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/shopspring/decimal"
)

type HomeHandler struct {
	SaleService          service.SaleService
	DeliveryOrderService service.DeliveryOrderService
	Tmpl                 tmpls.Cache
}

func NewHomeHandler(saleSvc service.SaleService, deliverySvc service.DeliveryOrderService, t tmpls.Cache) *HomeHandler {
	return &HomeHandler{
		SaleService:          saleSvc,
		DeliveryOrderService: deliverySvc,
		Tmpl:                 t,
	}
}

func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	today := now.Format("2006-01-02")

	months := []string{
		"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
		"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
	}
	todayLabel := fmt.Sprintf("%d de %s de %d", now.Day(), months[now.Month()], now.Year())

	data := struct {
		UserName           string
		RoleLabel          string
		TodayDate          string
		TodaySalesTotal    string
		TodayInStoreCount  int
		TodayDeliveryCount int
		TotalPendingOrders int
		PendingOrders      int
		InTransitOrders    int
	}{
		RoleLabel:       "Usuario",
		TodayDate:       todayLabel,
		TodaySalesTotal: "0.00",
	}

	if auth.SessionStore != nil {
		if session, err := auth.SessionStore.Get(r, "mitsys-session"); err == nil {
			if name, ok := session.Values[auth.UserNameKey].(string); ok {
				data.UserName = name
			}
			isAdmin, _ := session.Values[auth.UserIsAdminKey].(bool)
			isCashier, _ := session.Values[auth.UserIsCashierKey].(bool)
			isDelivery, _ := session.Values[auth.UserIsDeliveryKey].(bool)

			if isAdmin {
				data.RoleLabel = "Administrador"
			} else if isCashier {
				data.RoleLabel = "Cajero"
			} else if isDelivery {
				data.RoleLabel = "Repartidor"
			}
		}
	}

	if h.SaleService != nil {
		sales, err := h.SaleService.ListSales(r.Context(), "", today)
		if err != nil {
			slog.Error("error loading today sales for home", "error", err)
		} else if sales != nil {
			total := decimal.Zero
			for _, s := range *sales {
				if s.Status != "paid" {
					continue
				}
				total = total.Add(s.TotalAmount)
				if s.SaleType == "delivery" {
					data.TodayDeliveryCount++
				} else {
					data.TodayInStoreCount++
				}
			}
			data.TodaySalesTotal = total.StringFixed(2)
		}
	}

	if h.DeliveryOrderService != nil {
		orders, err := h.DeliveryOrderService.ListDeliveryOrder(r.Context(), "")
		if err != nil {
			slog.Error("error loading delivery orders for home", "error", err)
		} else {
			for _, o := range orders {
				if o.DeliveryStatus == "pending" {
					data.PendingOrders++
				} else if o.DeliveryStatus == "in_transit" {
					data.InTransitOrders++
				}
			}
			data.TotalPendingOrders = data.PendingOrders + data.InTransitOrders
		}
	}

	h.Tmpl.Render(w, r, "home/home.html", data)
}
