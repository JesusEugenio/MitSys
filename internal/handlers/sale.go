package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

type SaleHandler struct {
	Service service.SaleService
	Tmpl    tmpls.Cache
}

func NewSaleHandler(s service.SaleService, t tmpls.Cache) *SaleHandler {
	return &SaleHandler{Service: s, Tmpl: t}
}

// GET /sale/
func (h *SaleHandler) ListSales(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	date := strings.TrimSpace(r.URL.Query().Get("date"))

	if status != "" && status != "pending" && status != "paid" && status != "cancelled" {
		http.Error(w, "el estatus no es válido", http.StatusBadRequest)
		return
	}

	if date != "" {
		_, err := time.Parse("2006-01-02", date)
		if err != nil {
			http.Error(w, "el formato de fecha debe ser YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	sales, err := h.Service.ListSales(r.Context(), status, date)
	if err != nil {
		slog.Error("error listing sales", "error", err)
		http.Error(w, "error al consultar el historial de ventas", http.StatusInternalServerError)
		return
	}

	h.Tmpl.Render(w, r, "sale/sales.html", sales)
}

// GET /sale/{id}
func (h *SaleHandler) GetSaleByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID de la venta es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		return
	}

	sale, err := h.Service.GetSaleByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSaleNotFound) {
			http.Error(w, "venta no encontrada", http.StatusNotFound)
			return
		}
		slog.Error("error getting sale details", "id", id, "error", err)
		http.Error(w, "error al consultar la venta", http.StatusInternalServerError)
		return
	}

	h.Tmpl.Render(w, r, "sale/detailsSale.html", sale)
}

// GET /sale/new
func (h *SaleHandler) CreateSaleForm(w http.ResponseWriter, r *http.Request) {
	h.Tmpl.Render(w, r, "sale/newSale.html", nil)
}

// POST /sale/new
func (h *SaleHandler) CreateSale(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	totalStr := strings.TrimSpace(r.Form.Get("total_amount"))
	saleType := strings.TrimSpace(r.Form.Get("sale_type"))
	status := strings.TrimSpace(r.Form.Get("status"))
	userIDStr := strings.TrimSpace(r.Form.Get("user_id"))
	customerIDStr := strings.TrimSpace(r.Form.Get("customer_id"))

	if totalStr == "" {
		http.Error(w, "el monto total es obligatorio", http.StatusBadRequest)
		return
	}

	totalAmount, err := decimal.NewFromString(totalStr)
	if err != nil {
		slog.Error("error creating totalAmount decimal", "error", err)
		http.Error(w, "el formato del monto total es incorrecto", http.StatusBadRequest)
		return
	}

	if totalAmount.LessThanOrEqual(decimal.Zero) {
		http.Error(w, "el monto total debe ser mayor que cero", http.StatusBadRequest)
		return
	}

	if saleType != "in_store" && saleType != "delivery" {
		http.Error(w, "el tipo de venta debe ser in_store o delivery", http.StatusBadRequest)
		return
	}

	if status == "" {
		status = "paid"
	}
	if status != "pending" && status != "paid" {
		http.Error(w, "el estatus inicial debe ser pending o paid", http.StatusBadRequest)
		return
	}

	var userID int
	if userIDStr != "" {
		userID, err = strconv.Atoi(userIDStr)
		if err != nil || userID <= 0 {
			http.Error(w, "el ID del usuario no es válido", http.StatusBadRequest)
			return
		}
	}

	var customerID int
	if customerIDStr != "" {
		customerID, err = strconv.Atoi(customerIDStr)
		if err != nil || customerID <= 0 {
			http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
			return
		}
	}

	newSale := models.Sale{
		TotalAmount: totalAmount,
		Status:      status,
		SaleType:    saleType,
		User:        models.User{ID: userID},
		Customer:    models.Customer{ID: customerID},
	}

	_, err = h.Service.CreateSale(r.Context(), newSale)
	if err != nil {
		slog.Error("error creating sale", "error", err)
		http.Error(w, "error al registrar la venta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/sale/")
	w.WriteHeader(http.StatusOK)
}

// GET /sale/update/{id}
func (h *SaleHandler) UpdateSaleForm(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID de la venta es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		return
	}

	sale, err := h.Service.GetSaleByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSaleNotFound) {
			http.Error(w, "venta no encontrada", http.StatusNotFound)
			return
		}
		slog.Error("error getting sale for update form", "id", id, "error", err)
		http.Error(w, "error al consultar la venta", http.StatusInternalServerError)
		return
	}

	h.Tmpl.Render(w, r, "sale/updateSale.html", sale)
}

// PUT /sale/update/{id}
func (h *SaleHandler) UpdateSale(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID de la venta es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	totalStr := strings.TrimSpace(r.Form.Get("total_amount"))
	saleType := strings.TrimSpace(r.Form.Get("sale_type"))
	status := strings.TrimSpace(r.Form.Get("status"))
	userIDStr := strings.TrimSpace(r.Form.Get("user_id"))
	customerIDStr := strings.TrimSpace(r.Form.Get("customer_id"))

	if totalStr == "" {
		http.Error(w, "el monto total es obligatorio", http.StatusBadRequest)
		return
	}

	totalAmount, err := decimal.NewFromString(totalStr)
	if err != nil {
		slog.Error("error creating totalAmount decimal", "error", err)
		http.Error(w, "el formato del monto total es incorrecto", http.StatusBadRequest)
		return
	}

	if totalAmount.LessThanOrEqual(decimal.Zero) {
		http.Error(w, "el monto total debe ser mayor que cero", http.StatusBadRequest)
		return
	}

	if saleType != "in_store" && saleType != "delivery" {
		http.Error(w, "el tipo de venta debe ser in_store o delivery", http.StatusBadRequest)
		return
	}

	if status != "pending" && status != "paid" && status != "cancelled" {
		http.Error(w, "el estatus debe ser pending, paid o cancelled", http.StatusBadRequest)
		return
	}

	var userID int
	if userIDStr != "" {
		userID, err = strconv.Atoi(userIDStr)
		if err != nil || userID <= 0 {
			http.Error(w, "el ID del usuario no es válido", http.StatusBadRequest)
			return
		}
	}

	var customerID int
	if customerIDStr != "" {
		customerID, err = strconv.Atoi(customerIDStr)
		if err != nil || customerID <= 0 {
			http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
			return
		}
	}

	updatedSale := models.Sale{
		ID:          id,
		TotalAmount: totalAmount,
		Status:      status,
		SaleType:    saleType,
		User:        models.User{ID: userID},
		Customer:    models.Customer{ID: customerID},
	}

	err = h.Service.UpdateSale(r.Context(), updatedSale)
	if err != nil {
		if errors.Is(err, service.ErrSaleNotFound) {
			http.Error(w, "venta no encontrada", http.StatusNotFound)
			return
		}
		slog.Error("error updating sale", "id", id, "error", err)
		http.Error(w, "error al actualizar la venta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/sale/")
	w.WriteHeader(http.StatusOK)
}

// DELETE /sale/delete/{id}
func (h *SaleHandler) CancelSale(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID de la venta es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID de la venta no es válido", http.StatusBadRequest)
		return
	}

	err = h.Service.CancelSale(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSaleNotFound) {
			http.Error(w, "venta no encontrada", http.StatusNotFound)
			return
		}
		slog.Error("error cancelling sale", "id", id, "error", err)
		http.Error(w, "error al cancelar la venta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/sale/")
	w.WriteHeader(http.StatusOK)
}