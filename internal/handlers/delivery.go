package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type DeliveryOrderHandler struct {
	Service service.DeliveryOrderService
	Tmpl    tmpls.Cache
}

func NewDeliveryOrderHandler(s service.DeliveryOrderService, t tmpls.Cache) *DeliveryOrderHandler {
	return &DeliveryOrderHandler{Service: s, Tmpl: t}
}

// GET /delivery/
func (h *DeliveryOrderHandler) ListDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))

	orders, err := h.Service.ListDeliveryOrder(r.Context(), status)
	if err != nil {
		slog.Error("error listing delivery orders", "status", status, "error", err)
		if strings.Contains(err.Error(), "invalid delivery status") {
			http.Error(w, "estado de entrega no válido", http.StatusBadRequest)
			return
		}
		http.Error(w, "error al consultar los pedidos a domicilio", http.StatusInternalServerError)
		return
	}

	h.Tmpl.Render(w, r, "delivery/deliveries.html", orders)
}

// GET /delivery/{id}
func (h *DeliveryOrderHandler) SearchDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		return
	}

	order, err := h.Service.SearchDeliveryOrder(r.Context(), id)
	if err != nil {
		slog.Error("error getting delivery order details", "id", id, "error", err)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "pedido a domicilio no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Tmpl.Render(w, r, "delivery/detailsDelivery.html", order)
}

// POST /delivery/new
func (h *DeliveryOrderHandler) CreateDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	saleIDStr := strings.TrimSpace(r.Form.Get("sale_id"))
	if saleIDStr == "" {
		http.Error(w, "el ID de la venta es obligatorio", http.StatusBadRequest)
		return
	}

	saleID, err := strconv.Atoi(saleIDStr)
	if err != nil || saleID <= 0 {
		http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		return
	}

	driverIDStr := strings.TrimSpace(r.Form.Get("driver_id"))
	if driverIDStr == "" {
		driverIDStr = strings.TrimSpace(r.Form.Get("user_id"))
	}

	var driver *models.User
	if driverIDStr != "" {
		driverID, err := strconv.Atoi(driverIDStr)
		if err != nil || driverID < 0 {
			http.Error(w, "el ID del repartidor no es válido", http.StatusBadRequest)
			return
		}
		if driverID > 0 {
			driver = &models.User{ID: driverID}
		}
	}

	newOrder := &models.Order{
		DeliveryStatus: "pending",
		Sale:           models.Sale{ID: saleID},
		User:           driver,
	}

	_, err = h.Service.CreateDeliveryOrder(r.Context(), newOrder)
	if err != nil {
		slog.Error("error creating delivery order", "error", err)
		http.Error(w, "error al registrar el pedido a domicilio", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/delivery")
	w.WriteHeader(http.StatusOK)
}

// GET /delivery/new
func (h *DeliveryOrderHandler) CreateDeliveryOrderForm(w http.ResponseWriter, r *http.Request) {
	h.Tmpl.Render(w, r, "delivery/newDelivery.html", nil)
}

// PUT /delivery/update/{id}
func (h *DeliveryOrderHandler) UpdateDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	deliveryStatus := strings.TrimSpace(r.Form.Get("delivery_status"))
	userIDStr := strings.TrimSpace(r.Form.Get("user_id"))

	if deliveryStatus == "" {
		http.Error(w, "el estado del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	if userIDStr == "" {
		userIDStr = strings.TrimSpace(r.Form.Get("user_id"))
	}

	var user *models.User
	if userIDStr != "" {
		userID, err := strconv.Atoi(userIDStr)
		if err != nil || userID < 0 {
			http.Error(w, "el ID del repartidor no es válido", http.StatusBadRequest)
			return
		}
		if userID > 0 {
			user = &models.User{ID: userID}
		}
	}

	updatedOrder := &models.Order{
		ID:             id,
		DeliveryStatus: deliveryStatus,
		User:           user,
	}

	err = h.Service.UpdateDeliveryOrder(r.Context(), updatedOrder)
	if err != nil {
		slog.Error("error updating delivery order", "id", id, "error", err)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "pedido a domicilio no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("HX-Redirect", "/delivery")
	w.WriteHeader(http.StatusOK)
}

// GET /delivery/update/{id}
func (h *DeliveryOrderHandler) UpdateDeliveryOrderForm(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		return
	}

	order, err := h.Service.SearchDeliveryOrder(r.Context(), id)
	if err != nil {
		slog.Error("error getting delivery order for update form", "id", id, "error", err)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "pedido a domicilio no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Tmpl.Render(w, r, "delivery/updateDelivery.html", order)
}

// DELETE /delivery/delete/{id}
func (h *DeliveryOrderHandler) CancelDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		return
	}

	err = h.Service.CancelDeliveryOrder(r.Context(), id)
	if err != nil {
		slog.Error("error cancelling delivery order", "id", id, "error", err)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "pedido a domicilio no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("HX-Redirect", "/delivery")
	w.WriteHeader(http.StatusOK)
}
