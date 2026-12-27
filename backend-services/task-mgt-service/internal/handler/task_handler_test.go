package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/task-mgt-service/internal/database"
)

type stubTaskService struct {
	tasks  []database.Task
	nextID uint
	err    error
}

func (s *stubTaskService) CreateTask(vehicleID uint, description string) (*database.Task, error) {
	if s.err != nil {
		return nil, s.err
	}
	s.nextID++
	t := database.Task{
		VehicleID:   vehicleID,
		TaskNumber:  "TSK-1-1",
		Description: description,
		Status:      "pending",
	}
	t.ID = s.nextID
	s.tasks = append(s.tasks, t)
	return &t, nil
}

func (s *stubTaskService) GetTasksByVehicleID(vehicleID uint) ([]database.Task, error) {
	if s.err != nil {
		return nil, s.err
	}
	var out []database.Task
	for _, t := range s.tasks {
		if t.VehicleID == vehicleID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *stubTaskService) UpdateTaskStatus(taskID uint, status string) (*database.Task, error) {
	if s.err != nil {
		return nil, s.err
	}
	for i := range s.tasks {
		if s.tasks[i].ID == taskID {
			s.tasks[i].Status = status
			return &s.tasks[i], nil
		}
	}
	return nil, errors.New("task not found")
}

func TestTaskHandler_LifecycleAndValidation(t *testing.T) {
	svc := &stubTaskService{}
	e := echo.New()
	NewTaskHandler(svc).RegisterRoutes(e)

	// Health
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health=%d", rec.Code)
	}

	// Create task
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vehicles/4/tasks", bytes.NewBufferString(`{"description":"Replace timing belt"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", rec.Code, rec.Body.String())
	}

	// Get tasks
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/4/tasks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get tasks=%d", rec.Code)
	}
	var tasks []database.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &tasks)
	if len(tasks) != 1 || tasks[0].Description != "Replace timing belt" {
		t.Errorf("unexpected tasks: %+v", tasks)
	}

	// Update status
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/tasks/1/status", bytes.NewBufferString(`{"status":"done"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status=%d", rec.Code)
	}

	// Invalid IDs -> 400
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/vehicles/bad/tasks"},
		{http.MethodGet, "/api/v1/vehicles/bad/tasks"},
		{http.MethodPatch, "/api/v1/tasks/bad/status"},
	} {
		rec = httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: status=%d, want 400", tc.method, tc.path, rec.Code)
		}
	}
}
