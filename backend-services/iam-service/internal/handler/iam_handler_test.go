package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/iam-service/internal/models"
)

type stubIamService struct {
	vehicles  []models.Vehicle
	customers []models.Customer
	loginErr  error
}

func (s *stubIamService) GetUserInfo(username string) (string, error) {
	return "User info for: " + username, nil
}
func (s *stubIamService) SyncProfile(id, email, name, phone, role, image string) (interface{}, error) {
	return map[string]string{"id": id, "email": email, "name": name, "role": role}, nil
}
func (s *stubIamService) GetProfile(id string) (interface{}, error) {
	if id == "missing" {
		return nil, errors.New("not found")
	}
	return models.Customer{ID: id, Name: "Alex", Email: "alex@example.com"}, nil
}
func (s *stubIamService) AddVehicle(v *models.Vehicle) error {
	v.ID = uint(len(s.vehicles) + 1)
	s.vehicles = append(s.vehicles, *v)
	return nil
}
func (s *stubIamService) GetVehicles(customerID string) ([]models.Vehicle, error) {
	return s.vehicles, nil
}
func (s *stubIamService) GetAllVehicles() ([]models.Vehicle, error) {
	return s.vehicles, nil
}
func (s *stubIamService) GetAllCustomers() ([]models.Customer, error) {
	return s.customers, nil
}
func (s *stubIamService) LoginAdmin(username, password string) (interface{}, error) {
	if s.loginErr != nil || username != "admin" {
		return nil, errors.New("invalid credentials")
	}
	return map[string]any{"id": "adm-1", "name": "Admin", "roles": []string{"admin", "super_admin"}}, nil
}
func (s *stubIamService) LoginCustomer(email, password string) (interface{}, error) {
	if s.loginErr != nil || email != "cust@example.com" {
		return nil, errors.New("invalid credentials")
	}
	return map[string]any{"id": "cu-1", "email": email, "roles": []string{"customer"}}, nil
}
func (s *stubIamService) RegisterCustomer(email, password, name, phone string) (interface{}, error) {
	if len(phone) != 10 {
		return nil, errors.New("invalid phone")
	}
	return map[string]any{"id": "cu-new", "email": email, "name": name}, nil
}
func (s *stubIamService) UpdateVehicle(v *models.Vehicle) error { return nil }
func (s *stubIamService) DeleteVehicle(id uint) error           { return nil }

func TestIamHandler_Routes(t *testing.T) {
	svc := &stubIamService{
		customers: []models.Customer{{ID: "cu-1", Name: "Nimal", Email: "nimal@example.com"}},
	}
	e := echo.New()
	NewIamHandler(svc).RegisterRoutes(e)

	// Health
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health=%d", rec.Code)
	}

	// GetUser missing query -> 400
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/user", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("GetUser missing param=%d, want 400", rec.Code)
	}

	// SyncProfile
	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewBufferString(`{"id":"cu-1","email":"a@b.com","name":"A","role":"CUSTOMER"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("SyncProfile=%d", rec.Code)
	}

	// GetProfile found & missing
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profile/cu-1", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("GetProfile found=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profile/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GetProfile missing=%d, want 404", rec.Code)
	}

	// Create, Update, List, Delete Vehicle
	req = httptest.NewRequest(http.MethodPost, "/api/v1/vehicle", bytes.NewBufferString(`{"make":"Land Rover","model":"Defender","year":2014,"plate_number":"WP KX-1001"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateVehicle=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/vehicles", nil))
	var vehicles []models.Vehicle
	_ = json.Unmarshal(rec.Body.Bytes(), &vehicles)
	if rec.Code != http.StatusOK || len(vehicles) != 1 {
		t.Errorf("GetAllVehicles=%d len=%d", rec.Code, len(vehicles))
	}

	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/vehicle/1", nil))
	if rec.Code != http.StatusNoContent {
		t.Errorf("DeleteVehicle=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/vehicle/notanumber", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("DeleteVehicle bad id=%d, want 400", rec.Code)
	}

	// Customers
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/customers", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("GetAllCustomers=%d", rec.Code)
	}

	// Login (customer email, admin username, invalid)
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"username":"cust@example.com","password":"pw"}`, http.StatusOK},
		{`{"username":"admin","password":"pw"}`, http.StatusOK},
		{`{"username":"unknown","password":"pw"}`, http.StatusUnauthorized},
	} {
		req = httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(tc.body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec = httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("Login %s: status=%d, want %d", tc.body, rec.Code, tc.want)
		}
	}

	// Register
	req = httptest.NewRequest(http.MethodPost, "/api/v1/register", bytes.NewBufferString(`{"email":"new@example.com","password":"secret","name":"New","phone":"0771234567"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("Register=%d", rec.Code)
	}
}
