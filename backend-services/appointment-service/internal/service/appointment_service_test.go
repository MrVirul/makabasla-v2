package service

import (
	"errors"
	"testing"
	"time"

	"github.com/makabas/appointment-service/internal/models"
	"github.com/makabas/appointment-service/internal/repository"
	"gorm.io/gorm"
)

type mockAppointmentRepo struct {
	getDataFunc func() (string, error)
	store       map[uint]*models.Appointment
	nextID      uint
	forceErr    error
}

func newMockAppointmentRepo() *mockAppointmentRepo {
	return &mockAppointmentRepo{
		store:  make(map[uint]*models.Appointment),
		nextID: 1,
		getDataFunc: func() (string, error) {
			return "appointment data", nil
		},
	}
}

func (m *mockAppointmentRepo) GetData() (string, error) {
	if m.getDataFunc != nil {
		return m.getDataFunc()
	}
	return "appointment data", nil
}

func (m *mockAppointmentRepo) Create(appt *models.Appointment) error {
	if m.forceErr != nil {
		return m.forceErr
	}
	appt.ID = m.nextID
	m.nextID++
	cp := *appt
	m.store[appt.ID] = &cp
	return nil
}

func (m *mockAppointmentRepo) GetByID(id uint) (*models.Appointment, error) {
	if m.forceErr != nil {
		return nil, m.forceErr
	}
	appt, ok := m.store[id]
	if !ok {
		return nil, nil
	}
	cp := *appt
	return &cp, nil
}

func (m *mockAppointmentRepo) List(filter repository.AppointmentFilter) ([]models.Appointment, error) {
	if m.forceErr != nil {
		return nil, m.forceErr
	}
	var out []models.Appointment
	for _, a := range m.store {
		if filter.VehicleID != 0 && a.VehicleID != filter.VehicleID {
			continue
		}
		if filter.CustomerID != "" && a.CustomerID != filter.CustomerID {
			continue
		}
		if filter.TechnicianID != "" && a.TechnicianID != filter.TechnicianID {
			continue
		}
		if filter.Status != "" && a.Status != filter.Status {
			continue
		}
		out = append(out, *a)
	}
	return out, nil
}

func (m *mockAppointmentRepo) Update(appt *models.Appointment) error {
	if m.forceErr != nil {
		return m.forceErr
	}
	cp := *appt
	m.store[appt.ID] = &cp
	return nil
}

func (m *mockAppointmentRepo) Delete(id uint) error {
	if m.forceErr != nil {
		return m.forceErr
	}
	if _, ok := m.store[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.store, id)
	return nil
}

func TestAppointmentService_ProcessData(t *testing.T) {
	tests := []struct {
		name     string
		mockData string
		mockErr  error
		want     string
		wantErr  bool
	}{
		{
			name:     "Success: Format raw data with prefix",
			mockData: "sample-appointment",
			want:     "Processed: sample-appointment",
		},
		{
			name:    "Failure: Repository returns connection error",
			mockErr: errors.New("connection reset"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockAppointmentRepo()
			repo.getDataFunc = func() (string, error) { return tt.mockData, tt.mockErr }
			svc := NewAppointmentService(repo)

			got, err := svc.ProcessData()
			if (err != nil) != tt.wantErr {
				t.Fatalf("ProcessData() err=%v, wantErr=%v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ProcessData()=%q, want %q", got, tt.want)
			}
		})
	}
}

func TestAppointmentService_CreateAndValidate(t *testing.T) {
	repo := newMockAppointmentRepo()
	svc := NewAppointmentService(repo)

	invalidCases := []struct {
		name  string
		input CreateAppointmentInput
	}{
		{"missing vehicle", CreateAppointmentInput{CustomerID: "cu-1", Title: "Service", ScheduledAt: "2026-12-30"}},
		{"missing customer", CreateAppointmentInput{VehicleID: 1, Title: "Service", ScheduledAt: "2026-12-30"}},
		{"missing title", CreateAppointmentInput{VehicleID: 1, CustomerID: "cu-1", ScheduledAt: "2026-12-30"}},
		{"invalid date", CreateAppointmentInput{VehicleID: 1, CustomerID: "cu-1", Title: "Oil Change", ScheduledAt: "not-a-date"}},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateAppointment(tc.input)
			if !errors.Is(err, ErrInvalidAppointment) {
				t.Fatalf("expected ErrInvalidAppointment, got %v", err)
			}
		})
	}

	created, err := svc.CreateAppointment(CreateAppointmentInput{
		VehicleID:    7,
		CustomerID:   "cu-101",
		TechnicianID: "tech-1",
		Title:        "  Full Suspension Check  ",
		Notes:        "Check front shocks",
		ScheduledAt:  "2026-12-31T10:00:00Z",
	})
	if err != nil {
		t.Fatalf("CreateAppointment() failed: %v", err)
	}
	if created.ID == 0 || created.Status != StatusScheduled || created.Title != "Full Suspension Check" {
		t.Fatalf("unexpected appointment created: %+v", created)
	}
}

func TestAppointmentService_StatusTransitions(t *testing.T) {
	repo := newMockAppointmentRepo()
	svc := NewAppointmentService(repo)

	appt, err := svc.CreateAppointment(CreateAppointmentInput{
		VehicleID:   2,
		CustomerID:  "cu-1",
		Title:       "Winch Installation",
		ScheduledAt: "2026-12-31",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Illegal jump scheduled -> completed
	if _, err := svc.UpdateAppointmentStatus(appt.ID, StatusCompleted); !errors.Is(err, ErrInvalidStatusChange) {
		t.Fatalf("expected ErrInvalidStatusChange, got %v", err)
	}

	// Valid progression: scheduled -> confirmed -> in_progress -> completed
	for _, next := range []string{StatusConfirmed, StatusInProgress, StatusCompleted} {
		updated, err := svc.UpdateAppointmentStatus(appt.ID, next)
		if err != nil {
			t.Fatalf("transition to %s failed: %v", next, err)
		}
		if updated.Status != next {
			t.Fatalf("status=%s, want %s", updated.Status, next)
		}
	}

	// Cannot transition out of completed
	if _, err := svc.UpdateAppointmentStatus(appt.ID, StatusCancelled); !errors.Is(err, ErrInvalidStatusChange) {
		t.Fatalf("expected ErrInvalidStatusChange after completed, got %v", err)
	}
}

func TestAppointmentService_UpdateDeleteAndSummary(t *testing.T) {
	repo := newMockAppointmentRepo()
	svc := NewAppointmentService(repo)

	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	a1, _ := svc.CreateAppointment(CreateAppointmentInput{
		VehicleID:   1,
		CustomerID:  "cu-1",
		Title:       "Brake Pad Replacement",
		ScheduledAt: tomorrow,
	})
	a2, _ := svc.CreateAppointment(CreateAppointmentInput{
		VehicleID:    2,
		CustomerID:   "cu-2",
		TechnicianID: "tech-9",
		Title:        "Snorkel Fitment",
		ScheduledAt:  tomorrow,
	})
	_, _ = svc.UpdateAppointmentStatus(a2.ID, StatusConfirmed)

	newTitle := "Brake Pad & Rotor Replacement"
	updated, err := svc.UpdateAppointment(a1.ID, UpdateAppointmentInput{Title: &newTitle})
	if err != nil || updated.Title != newTitle {
		t.Fatalf("UpdateAppointment failed: %+v, err=%v", updated, err)
	}

	summary, err := svc.GetSummary()
	if err != nil {
		t.Fatalf("GetSummary failed: %v", err)
	}
	if summary.Total != 2 || summary.ByStatus[StatusScheduled] != 1 || summary.ByStatus[StatusConfirmed] != 1 {
		t.Errorf("unexpected summary counts: %+v", summary)
	}
	if summary.Unassigned != 1 || summary.Upcoming != 2 {
		t.Errorf("expected unassigned=1 upcoming=2, got %+v", summary)
	}

	if err := svc.DeleteAppointment(a1.ID); err != nil {
		t.Fatalf("DeleteAppointment failed: %v", err)
	}
	if _, err := svc.GetAppointment(a1.ID); !errors.Is(err, ErrAppointmentNotFound) {
		t.Fatalf("expected ErrAppointmentNotFound after delete, got %v", err)
	}
}
