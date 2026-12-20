package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/appointment-service/internal/models"
	"github.com/makabas/appointment-service/internal/repository"
	"github.com/makabas/appointment-service/internal/service"
	"gorm.io/gorm"
)

type stubRepo struct {
	items  map[uint]*models.Appointment
	nextID uint
}

func newStubRepo() *stubRepo {
	return &stubRepo{items: map[uint]*models.Appointment{}, nextID: 1}
}

func (s *stubRepo) GetData() (string, error) { return "ok", nil }
func (s *stubRepo) Create(a *models.Appointment) error {
	a.ID = s.nextID
	s.nextID++
	cp := *a
	s.items[a.ID] = &cp
	return nil
}
func (s *stubRepo) GetByID(id uint) (*models.Appointment, error) {
	a, ok := s.items[id]
	if !ok {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}
func (s *stubRepo) List(filter repository.AppointmentFilter) ([]models.Appointment, error) {
	var list []models.Appointment
	for _, a := range s.items {
		if filter.Status != "" && a.Status != filter.Status {
			continue
		}
		if filter.VehicleID != 0 && a.VehicleID != filter.VehicleID {
			continue
		}
		list = append(list, *a)
	}
	return list, nil
}
func (s *stubRepo) Update(a *models.Appointment) error {
	cp := *a
	s.items[a.ID] = &cp
	return nil
}
func (s *stubRepo) Delete(id uint) error {
	if _, ok := s.items[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(s.items, id)
	return nil
}

func newTestServer() *echo.Echo {
	e := echo.New()
	svc := service.NewAppointmentService(newStubRepo())
	h := NewAppointmentHandler(svc)
	h.RegisterRoutes(e)
	return e
}

func TestAppointmentHandler_FullLifecycle(t *testing.T) {
	e := newTestServer()

	// 1. Health check
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status=%d", rec.Code)
	}

	// 2. Create appointment
	payload := `{"vehicle_id":5,"customer_id":"cu-1","title":"4x4 Suspension Lift","scheduled_at":"2026-12-30T09:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/appointment", bytes.NewBufferString(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}

	var created models.Appointment
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created: %v", err)
	}
	if created.ID != 1 || created.Status != service.StatusScheduled {
		t.Fatalf("unexpected created appointment: %+v", created)
	}

	// 3. List appointments with filter
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/appointment/list?vehicle_id=5", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d", rec.Code)
	}
	var list []models.Appointment
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("expected 1 appointment, got %d", len(list))
	}

	// 4. Patch status -> confirmed
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/appointment/1/status", bytes.NewBufferString(`{"status":"confirmed"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 5. Invalid status transition -> 409 Conflict
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/appointment/1/status", bytes.NewBufferString(`{"status":"completed"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict, got %d", rec.Code)
	}

	// 6. Summary endpoint
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/appointment/summary", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("summary status=%d", rec.Code)
	}

	// 7. Delete appointment
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/appointment/1", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", rec.Code)
	}

	// 8. Get deleted -> 404
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/appointment/1", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", rec.Code)
	}
}

func TestAppointmentHandler_BadInputs(t *testing.T) {
	e := newTestServer()

	cases := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/api/v1/appointment/abc", "", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/appointment/list?vehicle_id=bad", "", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/appointment", `{"vehicle_id":0}`, http.StatusBadRequest},
		{http.MethodPut, "/api/v1/appointment/999", `{"title":"x"}`, http.StatusNotFound},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s: status=%d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
