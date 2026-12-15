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
)

type DeliveryOrderHandler struct {
	Service      service.DeliveryOrderService
	UsersService service.UsersService
	Tmpl         tmpls.Cache
	Logger       *slog.Logger
}

func NewDeliveryOrderHandler(s service.DeliveryOrderService, u service.UsersService, t tmpls.Cache, logger *slog.Logger) *DeliveryOrderHandler {
	return &DeliveryOrderHandler{Service: s, UsersService: u, Tmpl: t, Logger: logger}
}

func (h *DeliveryOrderHandler) getDeliveryDrivers(r *http.Request) ([]models.User, error) {
	if h.UsersService == nil {
		return nil, nil
	}
	users, err := h.UsersService.SearchAllUsers(r.Context())
	if err != nil {
		return nil, err
	}
	var drivers []models.User
	for _, u := range users {
		if u.IsDelivery {
			drivers = append(drivers, u)
		}
	}
	return drivers, nil
}

// GET /delivery/
func (h *DeliveryOrderHandler) ListDeliveryOrder(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))

	orders, err := h.Service.ListDeliveryOrder(r.Context(), status)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDeliveryStatus):
			http.Error(w, "estado de entrega no válido", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to list delivery orders", "status", status, "err", err)
			http.Error(w, "error al consultar los pedidos a domicilio", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "get delivery orders list", "status", status)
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
		switch {
		case errors.Is(err, service.ErrInvalidDeliveryOrderID):
			http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrDeliveryOrderNotFound):
			http.Error(w, "pedido a domicilio no encontrado", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to get delivery order details", "id", id, "err", err)
			http.Error(w, "error al obtener los detalles del pedido a domicilio", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "get delivery order details", "id", id)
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

	userIDStr := strings.TrimSpace(r.Form.Get("user_id"))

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

	newOrder := &models.Order{
		DeliveryStatus: "pending",
		Sale:           models.Sale{ID: saleID},
		User:           user,
	}

	_, err = h.Service.CreateDeliveryOrder(r.Context(), newOrder)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidSaleID):
			http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrSaleNotFound):
			http.Error(w, "venta no encontrada", http.StatusBadRequest)
		case errors.Is(err, service.ErrSaleNotDelivery):
			http.Error(w, "la venta seleccionada no es de tipo envío a domicilio", http.StatusBadRequest)
		case errors.Is(err, service.ErrSaleCancelled):
			http.Error(w, "no se puede crear un pedido para una venta cancelada", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidDeliveryStatus):
			http.Error(w, "estado de entrega no válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidDeliveryData):
			http.Error(w, "los datos del pedido a domicilio no son válidos", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to create delivery order", "sale_id", saleID, "err", err)
			http.Error(w, "error al registrar el pedido a domicilio", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "delivery order created correctly", "sale_id", saleID)
	w.Header().Set("HX-Redirect", "/delivery")
	w.WriteHeader(http.StatusOK)
}

// GET /delivery/new
func (h *DeliveryOrderHandler) CreateDeliveryOrderForm(w http.ResponseWriter, r *http.Request) {
	drivers, err := h.getDeliveryDrivers(r)
	if err != nil {
		h.Logger.ErrorContext(r.Context(), "failed to load delivery drivers", "err", err)
		http.Error(w, "error al cargar los repartidores", http.StatusInternalServerError)
		return
	}

	data := struct {
		Drivers []models.User
	}{
		Drivers: drivers,
	}

	h.Logger.InfoContext(r.Context(), "get in create delivery order form")
	h.Tmpl.Render(w, r, "delivery/newDelivery.html", data)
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
	if deliveryStatus == "" {
		http.Error(w, "el estado del pedido es obligatorio", http.StatusBadRequest)
		return
	}

	userIDStr := strings.TrimSpace(r.Form.Get("user_id"))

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
		switch {
		case errors.Is(err, service.ErrInvalidDeliveryOrderID):
			http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrDeliveryOrderNotFound):
			http.Error(w, "pedido a domicilio no encontrado", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidDeliveryStatus):
			http.Error(w, "estado de entrega no válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrDeliveryDriverRequired):
			http.Error(w, "se requiere asignar un repartidor para este estado", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidDeliveryData):
			http.Error(w, "los datos del pedido a domicilio no son válidos", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to update delivery order", "id", id, "err", err)
			http.Error(w, "error al actualizar el pedido a domicilio", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "delivery order updated correctly", "id", updatedOrder.ID, "delivery_status", updatedOrder.DeliveryStatus)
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
		switch {
		case errors.Is(err, service.ErrInvalidDeliveryOrderID):
			http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrDeliveryOrderNotFound):
			http.Error(w, "pedido a domicilio no encontrado", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to get delivery order for update form", "id", id, "err", err)
			http.Error(w, "error al cargar el formulario de edición del pedido", http.StatusInternalServerError)
		}
		return
	}

	drivers, err := h.getDeliveryDrivers(r)
	if err != nil {
		h.Logger.ErrorContext(r.Context(), "failed to load delivery drivers", "err", err)
		http.Error(w, "error al cargar los repartidores", http.StatusInternalServerError)
		return
	}

	data := struct {
		Order   *models.Order
		Drivers []models.User
	}{
		Order:   order,
		Drivers: drivers,
	}

	h.Logger.InfoContext(r.Context(), "get in update delivery order form", "id", id)
	h.Tmpl.Render(w, r, "delivery/updateDelivery.html", data)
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
		switch {
		case errors.Is(err, service.ErrInvalidDeliveryOrderID):
			http.Error(w, "el ID del pedido no es válido", http.StatusBadRequest)
		case errors.Is(err, service.ErrDeliveryOrderNotFound):
			http.Error(w, "pedido a domicilio no encontrado", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to cancel delivery order", "id", id, "err", err)
			http.Error(w, "error al cancelar el pedido a domicilio", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "delivery order cancelled correctly", "id", id)
	w.Header().Set("HX-Redirect", "/delivery")
	w.WriteHeader(http.StatusOK)
}
