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

type mockInventoryService struct {
	err error
}

func (m *mockInventoryService) CreateProduct(ctx context.Context, p models.Product) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	id := 1
	return id, nil
}

func (m *mockInventoryService) SearchProducts(ctx context.Context, search string) ([]models.Product, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []models.Product{{ID: 100, CutName: "Ternera"}}, nil
}

func (m *mockInventoryService) GetCatalog(ctx context.Context, search string) (*[]models.Product, error) {
	if m.err != nil {
		return nil, m.err
	}
	list := []models.Product{{ID: 100, CutName: "Ternera"}}
	return &list, nil
}

func (m *mockInventoryService) ViewProduct(ctx context.Context, id int) (*models.Product, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &models.Product{ID: id, CutName: "Ternera"}, nil
}

func (m *mockInventoryService) UpdateProduct(ctx context.Context, id int, c models.Product) error {
	return m.err
}

func (m *mockInventoryService) DeleteProduct(ctx context.Context, id int) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return true, m.err
}

func newTestCacheInventory() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(
		"{{define \"base.html\"}}ok{{end}}{{define \"content\"}}ok{{end}}",
	))
	return tmpls.Cache{
		"inventory/newProduct.html":    stub,
		"inventory/catalog.html":       stub,
		"inventory/viewProduct.html":   stub,
		"inventory/updateProduct.html": stub,
		"inventory/deleteProduct.html": stub,
	}
}

func getIDInventory(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestCatalogInventoryHandler(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())
	rec := httptest.NewRecorder()

	h.GetCatalog(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GetCatalog status = % d, want 200", rec.Code)
	}

	hErr := NewInventoryHandler(&mockInventoryService{err: fmt.Errorf("db error")}, newTestCacheInventory())
	rec = httptest.NewRecorder()
	hErr.GetCatalog(rec, httptest.NewRequest(http.MethodGet, "/inventory/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GetCatalog error status = %d, want 500", rec.Code)
	}
}

func TestGetCatalogWithSearch(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?search=%20Ternera%20", nil)

	h.GetCatalog(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GetCatalog with search status = %d, want 200", rec.Code)
	}

	hErr := NewInventoryHandler(&mockInventoryService{err: fmt.Errorf("db error")}, newTestCacheInventory())
	rec = httptest.NewRecorder()
	reqErr := httptest.NewRequest(http.MethodGet, "/?search=%20Ternera%20", nil)

	hErr.GetCatalog(rec, reqErr)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GetCatalog with search status = %d, want 500", rec.Code)
	}
}

func TestViewProduct(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())
	rec := httptest.NewRecorder()

	h.ViewProduct(rec, getIDInventory(httptest.NewRequest(http.MethodGet, "/inventory/100", nil), "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("ViewProduct status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ViewProduct(rec, getIDInventory(httptest.NewRequest(http.MethodGet, "/inventory/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ViewProduct status = %d, want 400", rec.Code)
	}
}

func TestCreateProductHandler(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())

	form := url.Values{"cut_name": {"Ternera"}, "price_per_kilo": {"190.00"}, "available_stock": {"98"}, "is_active": {"true"}}
	req := httptest.NewRequest(http.MethodPost, "/inventory/new", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	h.CreateProduct(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateProduct status = %d, want 200", rec.Code)
	}

	if got := rec.Header().Get("HX-Redirect"); got != "/inventory/" {
		t.Fatalf("CreateProduct HX-Redirect = %q, want %q", got, "/inventory/")
	}

	badReq := httptest.NewRequest(http.MethodPost, "/inventory/new", strings.NewReader(url.Values{"cut_name": {""}}.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.CreateProduct(rec, badReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("CreateProduct empty status = %d, want 400", rec.Code)
	}
}

func TestUpdateProductHandler(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())

	form := url.Values{"cut_name": {"Ternera"}, "price_per_kilo": {"190.00"}, "available_stock": {"98"}, "is_active": {"true"}}
	putReq := httptest.NewRequest(http.MethodPut, "/inventory/update/100", strings.NewReader(form.Encode()))
	putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	putReq.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	h.UpdateProduct(rec, getIDInventory(putReq, "100"))
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateProduct status = %d, want 200", rec.Code)
	}

	if got := rec.Header().Get("HX-Redirect"); got != "/inventory/" {
		t.Fatalf("UpdateProduct HX-Redirect = %q, want %q", got, "/inventory/")
	}

	rec = httptest.NewRecorder()
	h.UpdateProduct(rec, getIDInventory(httptest.NewRequest(http.MethodPut, "/inventory/update/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("UpdateProduct invalid ID status = %d, want 400", rec.Code)
	}
}

func TestDeleteProductHandler(t *testing.T) {
	h := NewInventoryHandler(&mockInventoryService{}, newTestCacheInventory())

	form := url.Values{"cut_name": {"Ternera"}, "price_per_kilo": {"190.00"}, "available_stock": {"98"}, "is_active": {"true"}}
	putReq := httptest.NewRequest(http.MethodPost, "/inventory/delete/100", strings.NewReader(form.Encode()))
	putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.DeleteProduct(rec, getIDInventory(putReq, "100"))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("DeleteProduct status = %d, want 303", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.DeleteProduct(rec, getIDInventory(httptest.NewRequest(http.MethodPut, "/inventory/delete/abc", nil), "abc"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DeleteProduct invalid ID status = %d, want 400", rec.Code)
	}
}
