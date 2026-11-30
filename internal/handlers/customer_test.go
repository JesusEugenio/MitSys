package handlers

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
	"github.com/go-chi/chi/v5"
)

type mockCustomerService struct {
	err error
}

func (m *mockCustomerService) ListCustomers(ctx context.Context, search string) ([]models.Customer, error) {
	return []models.Customer{{ID: 100, FullName: "Carlos Ruiz", IsActive: true}}, m.err
}

func (m *mockCustomerService) GetCustomerByID(ctx context.Context, id int) (models.Customer, error) {
	if m.err != nil {
		return models.Customer{}, m.err
	}
	return models.Customer{ID: id, FullName: "Carlos Ruiz", IsActive: true}, nil
}

func (m *mockCustomerService) CreateCustomer(ctx context.Context, c models.Customer) (int, error) {
	return 1, m.err
}

func (m *mockCustomerService) UpdateCustomer(ctx context.Context, c models.Customer) error {
	return m.err
}

func (m *mockCustomerService) DeleteCustomer(ctx context.Context, id int) error {
	return m.err
}

func newTestCache() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(`{{define "base.html"}}ok{{end}}{{define "content"}}ok{{end}}`))
	return tmpls.Cache{
		"customers/customers.html":       stub,
		"customers/detailsCustomer.html": stub,
		"customers/newCustomer.html":     stub,
		"customers/updateCustomer.html":  stub,
	}
}

func getID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestListCustomersHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCache())
	rec := httptest.NewRecorder()
	h.ListCustomers(rec, httptest.NewRequest(http.MethodGet, "/customers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ListCustomers status = %d, want 200", rec.Code)
	}

	hErr := NewCustomerHandler(&mockCustomerService{err: fmt.Errorf("db error")}, newTestCache())
	rec = httptest.NewRecorder()
	hErr.ListCustomers(rec, httptest.NewRequest(http.MethodGet, "/customers", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ListCustomers error status = %d, want 500", rec.Code)
	}
}

func TestGetCustomerByIDHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCache())

	rec := httptest.NewRecorder()
	h.GetCustomerByID(rec, getID(httptest.NewRequest(http.MethodGet, "/customers/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GetCustomerByID status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.GetCustomerByID(rec, getID(httptest.NewRequest(http.MethodGet, "/customers/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GetCustomerByID invalid status = %d, want 400", rec.Code)
	}
}

func TestCreateCustomerHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCache())

	form := url.Values{"full_name": {"Juan"}, "address": {"Centro 123"}, "phone": {"4491234567"}}
	req := httptest.NewRequest(http.MethodPost, "/customers/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.CreateCustomer(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateCustomer status = %d, want 200", rec.Code)
	}

	badReq := httptest.NewRequest(http.MethodPost, "/customers/new", strings.NewReader(url.Values{"full_name": {""}}.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.CreateCustomer(rec, badReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CreateCustomer empty status = %d, want 400", rec.Code)
	}
}

func TestUpdateCustomerHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCache())

	form := url.Values{"full_name": {"Juan"}, "address": {"Centro 123"}, "phone": {"4491234567"}}
	putReq := httptest.NewRequest(http.MethodPut, "/customers/update/100", strings.NewReader(form.Encode()))
	putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.UpdateCustomer(rec, getID(putReq, "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateCustomer status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.UpdateCustomer(rec, getID(httptest.NewRequest(http.MethodPut, "/customers/update/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("UpdateCustomer invalid id status = %d, want 400", rec.Code)
	}
}

func TestDeleteCustomerHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCache())

	rec := httptest.NewRecorder()
	h.DeleteCustomer(rec, getID(httptest.NewRequest(http.MethodDelete, "/customers/delete/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("DeleteCustomer status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.DeleteCustomer(rec, getID(httptest.NewRequest(http.MethodDelete, "/customers/delete/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DeleteCustomer invalid id status = %d, want 400", rec.Code)
	}
}
