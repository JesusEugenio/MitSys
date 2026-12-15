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

type mockDeliveryOrderService struct {
	err          error
	statusFilter string
	created      *models.Order
	updated      *models.Order
	cancelledID  int
}

func (m *mockDeliveryOrderService) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	if m.err != nil {
		return -1, m.err
	}
	m.created = dO
	return 1, nil
}

func (m *mockDeliveryOrderService) SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &models.Order{
		ID:             id,
		DeliveryStatus: "pending",
		Sale:           models.Sale{ID: 10},
	}, nil
}

func (m *mockDeliveryOrderService) ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error) {
	m.statusFilter = statusFilter
	if m.err != nil {
		return nil, m.err
	}
	return []*models.Order{
		{ID: 100, DeliveryStatus: "pending", Sale: models.Sale{ID: 10}},
	}, nil
}

func (m *mockDeliveryOrderService) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	if m.err != nil {
		return m.err
	}
	m.updated = dO
	return nil
}

func (m *mockDeliveryOrderService) CancelDeliveryOrder(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.cancelledID = id
	return nil
}

func newDeliveryTestCache() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(
		"{{define \"base.html\"}}ok{{end}}{{define \"content\"}}ok{{end}}",
	))
	return tmpls.Cache{
		"delivery/deliveries.html":      stub,
		"delivery/detailsDelivery.html": stub,
		"delivery/newDelivery.html":     stub,
		"delivery/updateDelivery.html":  stub,
	}
}

func TestCreateDeliveryOrderFormHandler(t *testing.T) {
	testCases := []struct {
		name       string
		usersErr   error
		wantStatus int
	}{
		{
			name:       "success | render create form",
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | internal server error loading drivers",
			usersErr:   fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewDeliveryOrderHandler(
				&mockDeliveryOrderService{},
				&mockUsersService{err: tc.usersErr},
				newDeliveryTestCache(),
				newDiscardLogger(),
			)
			rec := httptest.NewRecorder()

			h.CreateDeliveryOrderForm(rec, httptest.NewRequest(http.MethodGet, "/delivery/new", nil))
			if rec.Code != tc.wantStatus {
				t.Fatalf("CreateDeliveryOrderForm status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestListDeliveryOrderHandler(t *testing.T) {
	testCases := []struct {
		name       string
		target     string
		svcErr     error
		wantStatus int
		wantFilter string
	}{
		{
			name:       "success | list delivery orders with status filter",
			target:     "/delivery?status=%20pending%20",
			wantStatus: http.StatusOK,
			wantFilter: "pending",
		},
		{
			name:       "error | invalid delivery status",
			target:     "/delivery?status=invalid",
			svcErr:     service.ErrInvalidDeliveryStatus,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			target:     "/delivery",
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderService{err: tc.svcErr}
			h := NewDeliveryOrderHandler(mock, &mockUsersService{}, newDeliveryTestCache(), newDiscardLogger())
			rec := httptest.NewRecorder()

			h.ListDeliveryOrder(rec, httptest.NewRequest(http.MethodGet, tc.target, nil))
			if rec.Code != tc.wantStatus {
				t.Fatalf("ListDeliveryOrder status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK && mock.statusFilter != tc.wantFilter {
				t.Errorf("ListDeliveryOrder statusFilter = %q, want %q", mock.statusFilter, tc.wantFilter)
			}
		})
	}
}

func TestSearchDeliveryOrderHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | render delivery order details",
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
			name:       "error | delivery order not found",
			id:         "999",
			svcErr:     service.ErrDeliveryOrderNotFound,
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
			h := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: tc.svcErr}, &mockUsersService{}, newDeliveryTestCache(), newDiscardLogger())
			req := withChiID(httptest.NewRequest(http.MethodGet, "/delivery/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.SearchDeliveryOrder(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("SearchDeliveryOrder status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestCreateDeliveryOrderHandler(t *testing.T) {
	validForm := url.Values{
		"sale_id": {"10"},
		"user_id": {"2"},
	}

	testCases := []struct {
		name       string
		form       url.Values
		svcErr     error
		wantStatus int
		wantDriver int
	}{
		{
			name:       "success | create delivery order with driver and HTMX redirect",
			form:       validForm,
			wantStatus: http.StatusOK,
			wantDriver: 2,
		},
		{
			name: "success | create delivery order without driver",
			form: url.Values{
				"sale_id": {"10"},
			},
			wantStatus: http.StatusOK,
			wantDriver: 0,
		},
		{
			name: "error | empty sale_id",
			form: url.Values{
				"sale_id": {""},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | invalid sale_id",
			form: url.Values{
				"sale_id": {"abc"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | invalid user_id",
			form: url.Values{
				"sale_id": {"10"},
				"user_id": {"-1"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | service invalid sale id",
			form:       validForm,
			svcErr:     service.ErrInvalidSaleID,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | sale not found",
			form:       validForm,
			svcErr:     service.ErrSaleNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | sale is not delivery type",
			form:       validForm,
			svcErr:     service.ErrSaleNotDelivery,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | sale is cancelled",
			form:       validForm,
			svcErr:     service.ErrSaleCancelled,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid delivery status",
			form:       validForm,
			svcErr:     service.ErrInvalidDeliveryStatus,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid delivery data",
			form:       validForm,
			svcErr:     service.ErrInvalidDeliveryData,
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
			mock := &mockDeliveryOrderService{err: tc.svcErr}
			h := NewDeliveryOrderHandler(mock, &mockUsersService{}, newDeliveryTestCache(), newDiscardLogger())

			req := httptest.NewRequest(http.MethodPost, "/delivery/new", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			rec := httptest.NewRecorder()

			h.CreateDeliveryOrder(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("CreateDeliveryOrder status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/delivery" {
					t.Errorf("CreateDeliveryOrder HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/delivery")
				}
				if mock.created == nil || mock.created.Sale.ID != 10 || mock.created.DeliveryStatus != "pending" {
					t.Errorf("CreateDeliveryOrder payload = %+v, want Sale.ID=10 DeliveryStatus=pending", mock.created)
				}
				if tc.wantDriver > 0 && (mock.created.User == nil || mock.created.User.ID != tc.wantDriver) {
					t.Errorf("CreateDeliveryOrder User = %+v, want ID=%d", mock.created.User, tc.wantDriver)
				}
				if tc.wantDriver == 0 && mock.created.User != nil {
					t.Errorf("CreateDeliveryOrder User = %+v, want nil", mock.created.User)
				}
			}
		})
	}
}

func TestUpdateDeliveryOrderFormHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		usersErr   error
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
			name:       "error | delivery order not found",
			id:         "999",
			svcErr:     service.ErrDeliveryOrderNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error searching order",
			id:         "100",
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "error | internal server error loading drivers",
			id:         "100",
			usersErr:   fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewDeliveryOrderHandler(
				&mockDeliveryOrderService{err: tc.svcErr},
				&mockUsersService{err: tc.usersErr},
				newDeliveryTestCache(),
				newDiscardLogger(),
			)
			req := withChiID(httptest.NewRequest(http.MethodGet, "/delivery/update/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.UpdateDeliveryOrderForm(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateDeliveryOrderForm status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestUpdateDeliveryOrderHandler(t *testing.T) {
	validForm := url.Values{
		"delivery_status": {"in_transit"},
		"user_id":         {"3"},
	}

	testCases := []struct {
		name       string
		id         string
		form       url.Values
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | update delivery order with HTMX redirect",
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
			name:       "error | empty delivery_status",
			id:         "100",
			form:       url.Values{"delivery_status": {""}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | invalid user_id",
			id:   "100",
			form: url.Values{
				"delivery_status": {"pending"},
				"user_id":         {"abc"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | delivery order not found",
			id:         "999",
			form:       validForm,
			svcErr:     service.ErrDeliveryOrderNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid delivery status",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrInvalidDeliveryStatus,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | delivery driver required",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrDeliveryDriverRequired,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid delivery data",
			id:         "100",
			form:       validForm,
			svcErr:     service.ErrInvalidDeliveryData,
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
			mock := &mockDeliveryOrderService{err: tc.svcErr}
			h := NewDeliveryOrderHandler(mock, &mockUsersService{}, newDeliveryTestCache(), newDiscardLogger())

			req := httptest.NewRequest(http.MethodPut, "/delivery/update/"+tc.id, strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			req = withChiID(req, tc.id)
			rec := httptest.NewRecorder()

			h.UpdateDeliveryOrder(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateDeliveryOrder status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/delivery" {
					t.Errorf("UpdateDeliveryOrder HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/delivery")
				}
				if mock.updated == nil || mock.updated.ID != 100 || mock.updated.DeliveryStatus != "in_transit" || mock.updated.User == nil || mock.updated.User.ID != 3 {
					t.Errorf("UpdateDeliveryOrder payload = %+v, want ID=100 DeliveryStatus=in_transit User.ID=3", mock.updated)
				}
			}
		})
	}
}

func TestCancelDeliveryOrderHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | cancel delivery order with HTMX redirect",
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
			name:       "error | delivery order not found",
			id:         "999",
			svcErr:     service.ErrDeliveryOrderNotFound,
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
			mock := &mockDeliveryOrderService{err: tc.svcErr}
			h := NewDeliveryOrderHandler(mock, &mockUsersService{}, newDeliveryTestCache(), newDiscardLogger())

			req := withChiID(httptest.NewRequest(http.MethodDelete, "/delivery/delete/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.CancelDeliveryOrder(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("CancelDeliveryOrder status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/delivery" {
					t.Errorf("CancelDeliveryOrder HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/delivery")
				}
				if mock.cancelledID != 100 {
					t.Errorf("CancelDeliveryOrder cancelledID = %d, want 100", mock.cancelledID)
				}
			}
		})
	}
}
