package handlers

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log/slog"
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

type mockUsersService struct {
	err     error
	updated models.User
}

func (m *mockUsersService) SearchUserByID(ctx context.Context, id int) (*models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &models.User{ID: id, Email: "laura@gmail.com", FullName: "Laura Alvarez"}, nil
}

func (m *mockUsersService) SearchAllUsers(ctx context.Context) ([]models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []models.User{{ID: 1, Email: "laura@gmail.com", FullName: "Laura Alvarez"}}, nil
}

func (m *mockUsersService) CreateUser(ctx context.Context, user models.User) error {
	return m.err
}

func (m *mockUsersService) UpdateUser(ctx context.Context, user models.User) error {
	if m.err != nil {
		return m.err
	}
	m.updated = user
	return nil
}

func (m *mockUsersService) DeleteUser(ctx context.Context, id int) error {
	return m.err
}

func newTestCacheUsers() tmpls.Cache {
	stub := template.Must(template.New("stub").Parse(
		"{{define \"base.html\"}}ok{{end}}{{define \"content\"}}ok{{end}}",
	))
	return tmpls.Cache{
		"users/new.html":    stub,
		"users/list.html":   stub,
		"users/update.html": stub,
	}
}

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func withChiID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestCreateUserFormHandler(t *testing.T) {
	h := NewUsersHandler(&mockUsersService{}, newTestCacheUsers(), newDiscardLogger())
	rec := httptest.NewRecorder()

	h.CreateUserForm(rec, httptest.NewRequest(http.MethodGet, "/users/new", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("CreateUserForm status = %d, want 200", rec.Code)
	}
}

func TestGetAllUsersHandler(t *testing.T) {
	h := NewUsersHandler(&mockUsersService{}, newTestCacheUsers(), newDiscardLogger())
	rec := httptest.NewRecorder()
	h.GetAllUsers(rec, httptest.NewRequest(http.MethodGet, "/users", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GetAllUsers status = %d, want 200", rec.Code)
	}

	hErr := NewUsersHandler(&mockUsersService{err: fmt.Errorf("db error")}, newTestCacheUsers(), newDiscardLogger())
	rec = httptest.NewRecorder()
	hErr.GetAllUsers(rec, httptest.NewRequest(http.MethodGet, "/users", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GetAllUsers error status = %d, want 500", rec.Code)
	}
}

func TestCreateUserHandler(t *testing.T) {
	validForm := url.Values{
		"email":           {"laura@gmail.com"},
		"full_name":       {"Laura Alvarez"},
		"password":        {"password123"},
		"verify_password": {"password123"},
	}

	testCases := []struct {
		name       string
		form       url.Values
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | create user with HTMX redirect",
			form:       validForm,
			wantStatus: http.StatusOK,
		},
		{
			name: "error | empty inputs",
			form: url.Values{
				"email": {""},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "error | passwords do not match",
			form: url.Values{
				"email":           {"laura@gmail.com"},
				"full_name":       {"Laura Alvarez"},
				"password":        {"password123"},
				"verify_password": {"otra123456"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | password too short",
			form:       validForm,
			svcErr:     service.ErrPasswordTooShort,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | password too long",
			form:       validForm,
			svcErr:     service.ErrPasswordTooLong,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid email",
			form:       validForm,
			svcErr:     service.ErrInvalidEmail,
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
			h := NewUsersHandler(&mockUsersService{err: tc.svcErr}, newTestCacheUsers(), newDiscardLogger())
			req := httptest.NewRequest(http.MethodPost, "/users/new", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			rec := httptest.NewRecorder()

			h.CreateUser(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("CreateUser status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK && rec.Header().Get("HX-Redirect") != "/users" {
				t.Errorf("CreateUser HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/users")
			}
		})
	}
}

func TestUpdateUserFormHandler(t *testing.T) {
	testCases := []struct {
		name       string
		id         string
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | render update form",
			id:         "2",
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | invalid ID",
			id:         "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | user not found",
			id:         "999",
			svcErr:     service.ErrUserNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			id:         "2",
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewUsersHandler(&mockUsersService{err: tc.svcErr}, newTestCacheUsers(), newDiscardLogger())
			req := withChiID(httptest.NewRequest(http.MethodGet, "/users/update/"+tc.id, nil), tc.id)
			rec := httptest.NewRecorder()

			h.UpdateUserForm(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateUserForm status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestUpdateUserHandler(t *testing.T) {
	validForm := url.Values{
		"email":      {"laura@gmail.com"},
		"full_name":  {"Laura Alvarez"},
		"is_admin":   {"on"},
		"is_cashier": {"on"},
	}

	testCases := []struct {
		name       string
		id         string
		form       url.Values
		svcErr     error
		wantStatus int
	}{
		{
			name:       "success | update user with checkboxes",
			id:         "2",
			form:       validForm,
			wantStatus: http.StatusOK,
		},
		{
			name:       "error | invalid ID",
			id:         "abc",
			form:       validForm,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | empty inputs",
			id:         "2",
			form:       url.Values{"email": {""}, "full_name": {""}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | invalid email",
			id:         "2",
			form:       validForm,
			svcErr:     service.ErrInvalidEmail,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | user not found",
			id:         "999",
			form:       validForm,
			svcErr:     service.ErrUserNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "error | internal server error",
			id:         "2",
			form:       validForm,
			svcErr:     fmt.Errorf("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersService{err: tc.svcErr}
			h := NewUsersHandler(mock, newTestCacheUsers(), newDiscardLogger())

			req := httptest.NewRequest(http.MethodPost, "/users/update/"+tc.id, strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			req = withChiID(req, tc.id)
			rec := httptest.NewRecorder()

			h.UpdateUser(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("UpdateUser status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if rec.Header().Get("HX-Redirect") != "/users" {
					t.Errorf("UpdateUser HX-Redirect = %q, want %q", rec.Header().Get("HX-Redirect"), "/users")
				}
				if !mock.updated.IsAdmin || !mock.updated.IsCashier || mock.updated.IsDelivery {
					t.Errorf("UpdateUser roles = (admin=%v, cashier=%v, delivery=%v), want (true, true, false)",
						mock.updated.IsAdmin, mock.updated.IsCashier, mock.updated.IsDelivery)
				}
			}
		})
	}
}
