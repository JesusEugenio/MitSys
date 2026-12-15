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
	"github.com/JesusEugenio/MitSys/internal/service"
	"github.com/JesusEugenio/MitSys/internal/tmpls"
)

type mockCustomerService struct {
	err     error
	search  string
	created models.Customer
	updated models.Customer
}

func (m *mockCustomerService) ListCustomers(ctx context.Context, search string) (*[]models.Customer, error) {
	m.search = search
	if m.err != nil {
		return nil, m.err
	}
	list := []models.Customer{{ID: 100, FullName: "Carlos Ruiz", Address: "Centro 123", Phone: "4491234567"}}
	return &list, nil
}

func (m *mockCustomerService) GetCustomerByID(ctx context.Context, id int) (*models.Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &models.Customer{ID: id, FullName: "Carlos Ruiz", Address: "Centro 123", Phone: "4491234567"}, nil
}

func (m *mockCustomerService) CreateCustomer(ctx context.Context, c models.Customer) (*int, error) {
	if m.err != nil {
		return nil, m.err
	}
	m.created = c
	id := 1
	return &id, nil
}

func (m *mockCustomerService) UpdateCustomer(ctx context.Context, c models.Customer) error {
	if m.err != nil {
		return m.err
	}
	m.updated = c
	return nil
}

func newTestCacheCustomers() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(
		"{{define \"base.html\"}}ok{{end}}{{define \"content\"}}ok{{end}}",
	))
	return tmpls.Cache{
		"customers/customers.html":       stub,
		"customers/detailsCustomer.html": stub,
		"customers/newCustomer.html":     stub,
		"customers/updateCustomer.html":  stub,
	}
}

func getID(r *http.Request, id string) *http.Request {
	return withChiID(r, id)
}

func TestCreateCustomerFormHandler(t *testing.T) {
	h := NewCustomerHandler(&mockCustomerService{}, newTestCacheCustomers(), newDiscardLogger())
	rec := httptest.NewRecorder()

	h.CreateCustomerForm(rec, httptest.NewRequest(http.MethodGet, "/customers/new", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateCustomerForm status = %d, want 200", rec.Code)
	}
}

func TestListCustomersHandler(t *testing.T) {
	mock := &mockCustomerService{}
	h := NewCustomerHandler(mock, newTestCacheCustomers(), newDiscardLogger())
	rec := httptest.NewRecorder()

	h.ListCustomers(rec, httptest.NewRequest(http.MethodGet, "/customers?search=%20Carlos%20", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ListCustomers status = %d, want 200", rec.Code)
	}
	if mock.search != "Carlos" {
		t.Errorf("ListCustomers search = %q, want %q", mock.search, "Carlos")
	}

	hErr := NewCustomerHandler(&mockCustomerService{err: fmt.Errorf("db error")}, newTestCacheCustomers(), newDiscardLogger())
	rec = httptest.NewRecorder()
	hErr.ListCustomers(rec, httptest.NewRequest(http.MethodGet, "/customers", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ListCustomers error status = %d, want 500", rec.Code)
	}
}

func TestGetCustomerByIDHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | render customer details",
			id:         "100",
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | empty ID",
			id:         "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid ID",
			id:         "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | non-positive ID",
			id:         "0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | customer not found",
			id:         "999",
			svcErr:     service.ErrCustomerNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			id:         "100",
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewCustomerHandler(&mockCustomerService{err: tc.svcErr}, newTestCacheCustomers(), newDiscardLogger())
			req := withChiID(httptest.NewRequest(http.MethodGet, "/customers/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.GetCustomerByID(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("GetCustomerByID status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestCreateCustomerHandler(t *testing.T) {
	validForm := url.Values{
		"full_name": {"Juan Perez"},
		"address":   {"Centro 123"},
		"phone":     {"4491234567"},
	}

	testCases := []struct {
		name       string
		form       url.Values
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | create customer with HTMX redirect",
			form:       validForm,
			wantStatus: http.StatusOK,
		},
		{
			name: "error | empty inputs",
			form: url.Values{
				"full_name": {""},
				"address":   {""},
				"phone":     {""},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | handler full name exceeds 60 chars",
			form: url.Values{
				"full_name": {strings.Repeat("a", 61)},
				"address":   {"Centro 123"},
				"phone":     {"4491234567"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | handler address exceeds 255 chars",
			form: url.Values{
				"full_name": {"Juan Perez"},
				"address":   {strings.Repeat("a", 256)},
				"phone":     {"4491234567"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | handler phone exceeds 20 chars",
			form: url.Values{
				"full_name": {"Juan Perez"},
				"address":   {"Centro 123"},
				"phone":     {strings.Repeat("1", 21)},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service invalid customer data",
			form:       validForm,
			svcErr:     service.ErrInvalidCustomerData,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service full name too long",
			form:       validForm,
			svcErr:     service.ErrCustomerFullNameTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service address too long",
			form:       validForm,
			svcErr:     service.ErrCustomerAddressTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service phone too long",
			form:       validForm,
			svcErr:     service.ErrCustomerPhoneTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			form:       validForm,
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerService{err: tc.svcErr}
			h := NewCustomerHandler(mock, newTestCacheCustomers(), newDiscardLogger())

			req := httptest.NewRequest(http.MethodPost, "/customers/new", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			rec := httptest.NewRecorder()

			h.CreateCustomer(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("CreateCustomer status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/customers" {
					t.Errorf("CreateCustomer HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/customers")
				}
				if mock.created.FullName != "Juan Perez" || mock.created.Address != "Centro 123" || mock.created.Phone != "4491234567" {
					t.Errorf("CreateCustomer payload = %+v, want {FullName:Juan Perez Address:Centro 123 Phone:4491234567}", mock.created)
				}
			}
		})
	}
}

func TestUpdateCustomerFormHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | render update form",
			id:         "100",
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | empty ID",
			id:         "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid ID",
			id:         "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | non-positive ID",
			id:         "0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | customer not found",
			id:         "999",
			svcErr:     service.ErrCustomerNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			id:         "100",
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewCustomerHandler(&mockCustomerService{err: tc.svcErr}, newTestCacheCustomers(), newDiscardLogger())
			req := withChiID(httptest.NewRequest(http.MethodGet, "/customers/update/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.UpdateCustomerForm(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateCustomerForm status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestUpdateCustomerHandler(t *testing.T) {
	validForm := url.Values{
		"full_name": {"Juan Perez"},
		"address":   {"Centro 123"},
		"phone":     {"4491234567"},
	}

	testCases := []struct {
		name       string
		id         string
		form       url.Values
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | update customer with HTMX redirect",
			id:         "100",
			form:       validForm,
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | empty ID",
			id:         "",
			form:       validForm,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid ID",
			id:         "abc",
			form:       validForm,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | non-positive ID",
			id:         "0",
			form:       validForm,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | empty inputs",
			id:         "100",
			form:       url.Values{"full_name": {""}, "address": {""}, "phone": {""}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service invalid customer data",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrInvalidCustomerData,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service full name too long",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrCustomerFullNameTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service address too long",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrCustomerAddressTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service phone too long",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrCustomerPhoneTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | customer not found",
			id:         "999",
			form:       validForm,
			svcErr:     service.ErrCustomerNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			id:         "100",
			form:       validForm,
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerService{err: tc.svcErr}
			h := NewCustomerHandler(mock, newTestCacheCustomers(), newDiscardLogger())

			req := httptest.NewRequest(http.MethodPut, "/customers/update/"+tc.id, strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			req = withChiID(req, tc.id)
			rec := httptest.NewRecorder()

			h.UpdateCustomer(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateCustomer status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/customers" {
					t.Errorf("UpdateCustomer HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/customers")
				}
				if mock.updated.ID != 100 || mock.updated.FullName != "Juan Perez" || mock.updated.Address != "Centro 123" || mock.updated.Phone != "4491234567" {
					t.Errorf("UpdateCustomer payload = %+v, want {ID:100 FullName:Juan Perez Address:Centro 123 Phone:4491234567}", mock.updated)
				}
			}
		})
	}
}
