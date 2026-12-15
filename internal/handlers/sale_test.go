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
	"github.com/go-chi/chi/v5"
)

type mockSaleService struct {
	err error
}

func (m *mockSaleService) ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error) {
	if m.err != nil {
		return nil, m.err
	}
	list := []models.Sale{{ID: 100, Status: "paid", SaleType: "in_store"}}
	return &list, nil
}

func (m *mockSaleService) GetSaleByID(ctx context.Context, id int) (*models.Sale, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &models.Sale{ID: id, Status: "paid", SaleType: "in_store"}, nil
}

func (m *mockSaleService) CreateSale(ctx context.Context, sale models.Sale) (*int, error) {
	if m.err != nil {
		return nil, m.err
	}
	id := 1
	return &id, nil
}

func (m *mockSaleService) UpdateSaleStatus(ctx context.Context, id int, status string) error {
	return m.err
}

func (m *mockSaleService) CancelSale(ctx context.Context, id int) error {
	return m.err
}

func newSaleTestCache() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(`{{define "base.html"}}ok{{end}}{{define "content"}}ok{{end}}`))
	return tmpls.Cache{
		"sale/sales.html":       stub,
		"sale/detailsSale.html": stub,
		"sale/newSale.html":     stub,
		"sale/updateSale.html":  stub,
	}
}

func withSaleID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestListSalesHandler(t *testing.T) {
	h := NewSaleHandler(&mockSaleService{}, nil, nil, newSaleTestCache())

	rec := httptest.NewRecorder()
	h.ListSales(rec, httptest.NewRequest(http.MethodGet, "/sale/?status=paid&date=2026-12-01", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ListSales status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ListSales(rec, httptest.NewRequest(http.MethodGet, "/sale/?date=invalid", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ListSales invalid date status = %d, want 400", rec.Code)
	}

	hErr := NewSaleHandler(&mockSaleService{err: fmt.Errorf("db error")}, nil, nil, newSaleTestCache())
	rec = httptest.NewRecorder()
	hErr.ListSales(rec, httptest.NewRequest(http.MethodGet, "/sale/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ListSales error status = %d, want 500", rec.Code)
	}
}

func TestGetSaleByIDHandler(t *testing.T) {
	h := NewSaleHandler(&mockSaleService{}, nil, nil, newSaleTestCache())

	rec := httptest.NewRecorder()
	h.GetSaleByID(rec, withSaleID(httptest.NewRequest(http.MethodGet, "/sale/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GetSaleByID status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.GetSaleByID(rec, withSaleID(httptest.NewRequest(http.MethodGet, "/sale/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GetSaleByID invalid status = %d, want 400", rec.Code)
	}

	hNotFound := NewSaleHandler(&mockSaleService{err: service.ErrSaleNotFound}, nil, nil, newSaleTestCache())
	rec = httptest.NewRecorder()
	hNotFound.GetSaleByID(rec, withSaleID(httptest.NewRequest(http.MethodGet, "/sale/999", nil), "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GetSaleByID not found status = %d, want 404", rec.Code)
	}
}

func TestCreateSaleHandler(t *testing.T) {
	h := NewSaleHandler(&mockSaleService{}, nil, nil, newSaleTestCache())

	form := url.Values{"product_id": {"1"}, "weight_sold": {"1.5"}, "sale_type": {"in_store"}, "status": {"paid"}}
	req := httptest.NewRequest(http.MethodPost, "/sale/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.CreateSale(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateSale status = %d, want 200", rec.Code)
	}

	badForm := url.Values{"product_id": {"1"}, "weight_sold": {"0"}, "sale_type": {"in_store"}}
	badReq := httptest.NewRequest(http.MethodPost, "/sale/new", strings.NewReader(badForm.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.CreateSale(rec, badReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CreateSale zero total status = %d, want 400", rec.Code)
	}
}

func TestUpdateSaleHandler(t *testing.T) {
	h := NewSaleHandler(&mockSaleService{}, nil, nil, newSaleTestCache())

	form := url.Values{"status": {"paid"}}
	putReq := httptest.NewRequest(http.MethodPut, "/sale/update/100", strings.NewReader(form.Encode()))
	putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.UpdateSale(rec, withSaleID(putReq, "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateSale status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.UpdateSale(rec, withSaleID(httptest.NewRequest(http.MethodPut, "/sale/update/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("UpdateSale invalid id status = %d, want 400", rec.Code)
	}

	hNotFound := NewSaleHandler(&mockSaleService{err: service.ErrSaleNotFound}, nil, nil, newSaleTestCache())
	putNotFound := httptest.NewRequest(http.MethodPut, "/sale/update/999", strings.NewReader(form.Encode()))
	putNotFound.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	hNotFound.UpdateSale(rec, withSaleID(putNotFound, "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("UpdateSale not found status = %d, want 404", rec.Code)
	}
}

func TestCancelSaleHandler(t *testing.T) {
	h := NewSaleHandler(&mockSaleService{}, nil, nil, newSaleTestCache())

	rec := httptest.NewRecorder()
	h.CancelSale(rec, withSaleID(httptest.NewRequest(http.MethodDelete, "/sale/delete/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("CancelSale status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.CancelSale(rec, withSaleID(httptest.NewRequest(http.MethodDelete, "/sale/delete/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CancelSale invalid id status = %d, want 400", rec.Code)
	}

	hNotFound := NewSaleHandler(&mockSaleService{err: service.ErrSaleNotFound}, nil, nil, newSaleTestCache())
	rec = httptest.NewRecorder()
	hNotFound.CancelSale(rec, withSaleID(httptest.NewRequest(http.MethodDelete, "/sale/delete/999", nil), "999"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("CancelSale not found status = %d, want 404", rec.Code)
	}
}