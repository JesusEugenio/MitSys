package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
)

type CustomerHandler struct {
	Service service.CustomerService
	Tmpl    tmpls.Cache
}

func NewCustomerHandler(s service.CustomerService, t tmpls.Cache) *CustomerHandler {
	return &CustomerHandler{Service: s, Tmpl: t}
}

func (h *CustomerHandler) GetCustomerByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del cliente es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
		return
	}

	customer, err := h.Service.GetCustomerByID(r.Context(), id)
	if err != nil {
		slog.Error("error getting customer details", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Tmpl.Render(w, r, "customers/detailsCustomer.html", customer)
}

func (h *CustomerHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	customers, err := h.Service.ListCustomers(r.Context(), search)
	if err != nil {
		slog.Error("error listing customers", "error", err)
		http.Error(w, "error al consultar el directorio de clientes", http.StatusInternalServerError)
		return
	}

	h.Tmpl.Render(w, r, "customers/customers.html", customers)
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	fullName := strings.TrimSpace(r.Form.Get("full_name"))
	address := strings.TrimSpace(r.Form.Get("address"))
	phone := strings.TrimSpace(r.Form.Get("phone"))

	if fullName == "" {
		http.Error(w, "el nombre completo es obligatorio", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(fullName) > 60 {
		http.Error(w, "el nombre completo no puede exceder los 60 caracteres", http.StatusBadRequest)
		return
	}

	if address == "" {
		http.Error(w, "la dirección es obligatoria", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(address) > 255 {
		http.Error(w, "la dirección no puede exceder los 255 caracteres", http.StatusBadRequest)
		return
	}

	if phone == "" {
		http.Error(w, "el teléfono es obligatorio", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(phone) > 20 {
		http.Error(w, "el teléfono no puede exceder los 20 caracteres", http.StatusBadRequest)
		return
	}

	newCustomer := models.Customer{
		FullName: fullName,
		Address:  address,
		Phone:    phone,
	}

	_, err = h.Service.CreateCustomer(r.Context(), newCustomer)
	if err != nil {
		slog.Error("error creating customer", "error", err)
		http.Error(w, "error al registrar el cliente", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Redirect", "/customers")
	w.WriteHeader(http.StatusOK)
}

func (h *CustomerHandler) CreateCustomerForm(w http.ResponseWriter, r *http.Request) {
	h.Tmpl.Render(w, r, "customers/newCustomer.html", nil)
}

func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del cliente es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Error(w, "error leyendo formulario", http.StatusBadRequest)
		return
	}

	fullName := strings.TrimSpace(r.Form.Get("full_name"))
	address := strings.TrimSpace(r.Form.Get("address"))
	phone := strings.TrimSpace(r.Form.Get("phone"))

	if fullName == "" {
		http.Error(w, "el nombre completo es obligatorio", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(fullName) > 60 {
		http.Error(w, "el nombre completo no puede exceder los 60 caracteres", http.StatusBadRequest)
		return
	}

	if address == "" {
		http.Error(w, "la dirección es obligatoria", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(address) > 255 {
		http.Error(w, "la dirección no puede exceder los 255 caracteres", http.StatusBadRequest)
		return
	}

	if phone == "" {
		http.Error(w, "el teléfono es obligatorio", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(phone) > 20 {
		http.Error(w, "el teléfono no puede exceder los 20 caracteres", http.StatusBadRequest)
		return
	}

	updatedCustomer := models.Customer{
		ID:       id,
		FullName: fullName,
		Address:  address,
		Phone:    phone,
	}

	err = h.Service.UpdateCustomer(r.Context(), updatedCustomer)
	if err != nil {
		slog.Error("error updating customer", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("HX-Redirect", "/customers")
	w.WriteHeader(http.StatusOK)
}

func (h *CustomerHandler) UpdateCustomerForm(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del cliente es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
		return
	}

	customer, err := h.Service.GetCustomerByID(r.Context(), id)
	if err != nil {
		slog.Error("error getting customer for update form", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Tmpl.Render(w, r, "customers/updateCustomer.html", customer)
}

func (h *CustomerHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(chi.URLParam(r, "id"))
	if idStr == "" {
		http.Error(w, "el ID del cliente es obligatorio", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "el ID del cliente no es válido", http.StatusBadRequest)
		return
	}

	err = h.Service.DeleteCustomer(r.Context(), id)
	if err != nil {
		slog.Error("error deleting customer", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("HX-Redirect", "/customers")
	w.WriteHeader(http.StatusOK)
}
