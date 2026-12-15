package handlers

import (
	"errors"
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
	Logger  *slog.Logger
}

func NewCustomerHandler(s service.CustomerService, t tmpls.Cache, logger *slog.Logger) *CustomerHandler {
	return &CustomerHandler{Service: s, Tmpl: t, Logger: logger}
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
		switch {
		case errors.Is(err, service.ErrCustomerNotFound):
			http.Error(w, "cliente no encontrado", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to get customer details", "id", id, "err", err)
			http.Error(w, "error al obtener los detalles del cliente", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "get customer details", "id", id)
	h.Tmpl.Render(w, r, "customers/detailsCustomer.html", customer)
}

func (h *CustomerHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	customers, err := h.Service.ListCustomers(r.Context(), search)
	if err != nil {
		h.Logger.ErrorContext(r.Context(), "failed to list customers", "err", err)
		http.Error(w, "error al consultar el directorio de clientes", http.StatusInternalServerError)
		return
	}

	h.Logger.InfoContext(r.Context(), "get customers list")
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
		switch {
		case errors.Is(err, service.ErrInvalidCustomerData):
			http.Error(w, "todos los campos son obligatorios", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerFullNameTooLong):
			http.Error(w, "el nombre completo no puede exceder los 60 caracteres", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerAddressTooLong):
			http.Error(w, "la dirección no puede exceder los 255 caracteres", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerPhoneTooLong):
			http.Error(w, "el teléfono no puede exceder los 20 caracteres", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to create customer", "err", err)
			http.Error(w, "error al registrar el cliente", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "customer created correctly", "full_name", newCustomer.FullName)
	w.Header().Set("HX-Redirect", "/customers")
	w.WriteHeader(http.StatusOK)
}

func (h *CustomerHandler) CreateCustomerForm(w http.ResponseWriter, r *http.Request) {
	h.Logger.InfoContext(r.Context(), "get in create customer form")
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
		switch {
		case errors.Is(err, service.ErrCustomerNotFound):
			http.Error(w, "cliente no encontrado", http.StatusBadRequest)
		case errors.Is(err, service.ErrInvalidCustomerData):
			http.Error(w, "todos los campos son obligatorios", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerFullNameTooLong):
			http.Error(w, "el nombre completo no puede exceder los 60 caracteres", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerAddressTooLong):
			http.Error(w, "la dirección no puede exceder los 255 caracteres", http.StatusBadRequest)
		case errors.Is(err, service.ErrCustomerPhoneTooLong):
			http.Error(w, "el teléfono no puede exceder los 20 caracteres", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to update customer", "id", id, "err", err)
			http.Error(w, "error al actualizar el cliente", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "customer updated correctly", "id", updatedCustomer.ID, "full_name", updatedCustomer.FullName)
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
		switch {
		case errors.Is(err, service.ErrCustomerNotFound):
			http.Error(w, "cliente no encontrado", http.StatusBadRequest)
		default:
			h.Logger.ErrorContext(r.Context(), "failed to get customer for update form", "id", id, "err", err)
			http.Error(w, "error al cargar el formulario de edición del cliente", http.StatusInternalServerError)
		}
		return
	}

	h.Logger.InfoContext(r.Context(), "get in update customer form", "id", id)
	h.Tmpl.Render(w, r, "customers/updateCustomer.html", customer)
}
