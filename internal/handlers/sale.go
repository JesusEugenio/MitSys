package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JesusEugenio/MitSys/internal/auth"
	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

type SaleHandler struct {
	Service          service.SaleService
	InventoryService service.InventoryService
	CustomerService  service.CustomerService
	Tmpl             tmpls.Cache
}

func NewSaleHandler(s service.SaleService, inv service.InventoryService, cust service.CustomerService, t tmpls.Cache) *SaleHandler {
	return &SaleHandler{
		Service:          s,
		InventoryService: inv,
		CustomerService:  cust,
		Tmpl:             t,
	}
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
	products, err := h.InventoryService.SearchProducts(r.Context(), "")
	if err != nil {
		slog.Error("error loading products for sale form", "error", err)
		http.Error(w, "error al cargar los productos", http.StatusInternalServerError)
		return
	}

	customers, err := h.CustomerService.ListCustomers(r.Context(), "")
	if err != nil {
		slog.Error("error loading customers for sale form", "error", err)
		http.Error(w, "error al cargar los clientes", http.StatusInternalServerError)
		return
	}

	defaultSaleType := strings.TrimSpace(r.URL.Query().Get("sale_type"))

	data := struct {
		Products        []models.Product
		Customers       []models.Customer
		DefaultSaleType string
	}{
		Products:        products,
		DefaultSaleType: defaultSaleType,
	}
	if customers != nil {
		data.Customers = *customers
	}

	h.Tmpl.Render(w, r, "sale/newSale.html", data)
}

// POST /sale/new
func (h *SaleHandler) CreateSale(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	saleType := strings.TrimSpace(r.Form.Get("sale_type"))
	status := strings.TrimSpace(r.Form.Get("status"))
	customerIDStr := strings.TrimSpace(r.Form.Get("customer_id"))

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
	if auth.SessionStore != nil {
		if session, err := auth.SessionStore.Get(r, "mitsys-session"); err == nil {
			if id, ok := session.Values[auth.UserIDKey].(int); ok {
				userID = id
			}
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

	if saleType == "delivery" && customerID <= 0 {
		http.Error(w, "para ventas a domicilio debes seleccionar un cliente", http.StatusBadRequest)
		return
	}

	productIDs := r.Form["product_id"]
	weights := r.Form["weight_sold"]

	if len(productIDs) == 0 || len(productIDs) != len(weights) {
		http.Error(w, "debes agregar al menos un producto con su peso", http.StatusBadRequest)
		return
	}

	var saleProducts []models.SaleProduct
	for i := range productIDs {
		prodIDStr := strings.TrimSpace(productIDs[i])
		weightStr := strings.TrimSpace(weights[i])
		if prodIDStr == "" && weightStr == "" {
			continue
		}

		prodID, err := strconv.Atoi(prodIDStr)
		if err != nil || prodID <= 0 {
			http.Error(w, "el producto seleccionado no es válido", http.StatusBadRequest)
			return
		}

		weight, err := decimal.NewFromString(weightStr)
		if err != nil || weight.LessThanOrEqual(decimal.Zero) {
			http.Error(w, "el peso del producto debe ser mayor que cero", http.StatusBadRequest)
			return
		}

		saleProducts = append(saleProducts, models.SaleProduct{
			Product:    models.Product{ID: prodID},
			WeightSold: weight,
		})
	}

	if len(saleProducts) == 0 {
		http.Error(w, "debes agregar al menos un producto", http.StatusBadRequest)
		return
	}

	newSale := models.Sale{
		Status:       status,
		SaleType:     saleType,
		User:         models.User{ID: userID},
		Customer:     models.Customer{ID: customerID},
		SaleProducts: saleProducts,
	}

	_, err = h.Service.CreateSale(r.Context(), newSale)
	if err != nil {
		if errors.Is(err, service.ErrInsufficientStock) {
			http.Error(w, "no hay suficiente stock disponible para uno de los productos", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			http.Error(w, "uno de los productos seleccionados no existe o no está activo", http.StatusBadRequest)
			return
		}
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

	status := strings.TrimSpace(r.Form.Get("status"))
	if status != "pending" && status != "paid" {
		http.Error(w, "el estatus debe ser pending o paid", http.StatusBadRequest)
		return
	}

	err = h.Service.UpdateSaleStatus(r.Context(), id, status)
	if err != nil {
		if errors.Is(err, service.ErrSaleNotFound) {
			http.Error(w, "venta no encontrada", http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrSaleAlreadyCancelled) {
			http.Error(w, "no se puede actualizar una venta cancelada", http.StatusBadRequest)
			return
		}
		slog.Error("error updating sale status", "id", id, "error", err)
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
		if errors.Is(err, service.ErrSaleAlreadyCancelled) {
			http.Error(w, "la venta ya estaba cancelada", http.StatusBadRequest)
			return
		}
		slog.Error("error cancelling sale", "id", id, "error", err)
		http.Error(w, "error al cancelar la venta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/sale/")
	w.WriteHeader(http.StatusOK)
}