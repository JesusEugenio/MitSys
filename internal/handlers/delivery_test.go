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
	"github.com/jackc/pgx/v5"
)

type mockDeliveryOrderService struct {
	err error
}

func (m *mockDeliveryOrderService) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	if m.err != nil {
		return -1, m.err
	}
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
	if m.err != nil {
		return nil, m.err
	}
	return []*models.Order{
		{ID: 100, DeliveryStatus: "pending", Sale: models.Sale{ID: 10}},
	}, nil
}

func (m *mockDeliveryOrderService) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	return m.err
}

func (m *mockDeliveryOrderService) CancelDeliveryOrder(ctx context.Context, id int) error {
	return m.err
}

func newDeliveryTestCache() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(`{{define "base.html"}}ok{{end}}{{define "content"}}ok{{end}}`))
	return tmpls.Cache{
		"delivery/deliveries.html":      stub,
		"delivery/detailsDelivery.html": stub,
		"delivery/newDelivery.html":     stub,
		"delivery/updateDelivery.html":  stub,
	}
}

func TestListDeliveryOrderHandler(t *testing.T) {
	h := NewDeliveryOrderHandler(&mockDeliveryOrderService{}, nil, newDeliveryTestCache())
	rec := httptest.NewRecorder()
	h.ListDeliveryOrder(rec, httptest.NewRequest(http.MethodGet, "/delivery?status=pending", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ListDeliveryOrder status = %d, want 200", rec.Code)
	}

	hBad := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: fmt.Errorf("invalid delivery status")}, nil, newDeliveryTestCache())
	rec = httptest.NewRecorder()
	hBad.ListDeliveryOrder(rec, httptest.NewRequest(http.MethodGet, "/delivery?status=invalid", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ListDeliveryOrder invalid status = %d, want 400", rec.Code)
	}

	hErr := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: fmt.Errorf("db error")}, nil, newDeliveryTestCache())
	rec = httptest.NewRecorder()
	hErr.ListDeliveryOrder(rec, httptest.NewRequest(http.MethodGet, "/delivery", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ListDeliveryOrder error status = %d, want 500", rec.Code)
	}
}

func TestSearchDeliveryOrderHandler(t *testing.T) {
	h := NewDeliveryOrderHandler(&mockDeliveryOrderService{}, nil, newDeliveryTestCache())

	rec := httptest.NewRecorder()
	h.SearchDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodGet, "/delivery/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("SearchDeliveryOrder status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.SearchDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodGet, "/delivery/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("SearchDeliveryOrder invalid status = %d, want 400", rec.Code)
	}

	hNotFound := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: fmt.Errorf("not found: %w", pgx.ErrNoRows)}, nil, newDeliveryTestCache())
	rec = httptest.NewRecorder()
	hNotFound.SearchDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodGet, "/delivery/999", nil), "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("SearchDeliveryOrder not found status = %d, want 404", rec.Code)
	}
}

func TestCreateDeliveryOrderHandler(t *testing.T) {
	h := NewDeliveryOrderHandler(&mockDeliveryOrderService{}, nil, newDeliveryTestCache())

	recForm := httptest.NewRecorder()
	h.CreateDeliveryOrderForm(recForm, httptest.NewRequest(http.MethodGet, "/delivery/new", nil))
	if recForm.Code != http.StatusOK {
		t.Fatalf("CreateDeliveryOrderForm status = %d, want 200", recForm.Code)
	}

	form := url.Values{"sale_id": {"10"}, "user_id": {"2"}}
	req := httptest.NewRequest(http.MethodPost, "/delivery/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.CreateDeliveryOrder(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateDeliveryOrder status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("HX-Redirect") != "/delivery" {
		t.Fatalf("CreateDeliveryOrder HX-Redirect = %q, want /delivery", rec.Header().Get("HX-Redirect"))
	}

	badReq := httptest.NewRequest(http.MethodPost, "/delivery/new", strings.NewReader(url.Values{"sale_id": {""}}.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.CreateDeliveryOrder(rec, badReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CreateDeliveryOrder empty sale_id status = %d, want 400", rec.Code)
	}
}

func TestUpdateDeliveryOrderHandler(t *testing.T) {
	h := NewDeliveryOrderHandler(&mockDeliveryOrderService{}, nil, newDeliveryTestCache())

	recForm := httptest.NewRecorder()
	h.UpdateDeliveryOrderForm(recForm, getID(httptest.NewRequest(http.MethodGet, "/delivery/update/100", nil), "100"))
	if recForm.Code != http.StatusOK {
		t.Fatalf("UpdateDeliveryOrderForm status = %d, want 200", recForm.Code)
	}

	form := url.Values{"delivery_status": {"in_transit"}, "user_id": {"3"}}
	putReq := httptest.NewRequest(http.MethodPut, "/delivery/update/100", strings.NewReader(form.Encode()))
	putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.UpdateDeliveryOrder(rec, getID(putReq, "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateDeliveryOrder status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.UpdateDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodPut, "/delivery/update/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("UpdateDeliveryOrder invalid id status = %d, want 400", rec.Code)
	}

	hNotFound := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: fmt.Errorf("not found: %w", pgx.ErrNoRows)}, nil, newDeliveryTestCache())
	notFoundReq := httptest.NewRequest(http.MethodPut, "/delivery/update/999", strings.NewReader(form.Encode()))
	notFoundReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	hNotFound.UpdateDeliveryOrder(rec, getID(notFoundReq, "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("UpdateDeliveryOrder not found status = %d, want 404", rec.Code)
	}
}

func TestCancelDeliveryOrderHandler(t *testing.T) {
	h := NewDeliveryOrderHandler(&mockDeliveryOrderService{}, nil, newDeliveryTestCache())

	rec := httptest.NewRecorder()
	h.CancelDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodDelete, "/delivery/delete/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("CancelDeliveryOrder status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("HX-Redirect") != "/delivery" {
		t.Fatalf("CancelDeliveryOrder HX-Redirect = %q, want /delivery", rec.Header().Get("HX-Redirect"))
	}

	rec = httptest.NewRecorder()
	h.CancelDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodDelete, "/delivery/delete/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CancelDeliveryOrder invalid id status = %d, want 400", rec.Code)
	}

	hNotFound := NewDeliveryOrderHandler(&mockDeliveryOrderService{err: fmt.Errorf("not found: %w", pgx.ErrNoRows)}, nil, newDeliveryTestCache())
	rec = httptest.NewRecorder()
	hNotFound.CancelDeliveryOrder(rec, getID(httptest.NewRequest(http.MethodDelete, "/delivery/delete/999", nil), "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("CancelDeliveryOrder not found status = %d, want 404", rec.Code)
	}
}
