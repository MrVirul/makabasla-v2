package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/makabas/appointment-service/internal/models"
	"github.com/makabas/appointment-service/internal/repository"
)

const (
	StatusScheduled  = "scheduled"
	StatusConfirmed  = "confirmed"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
)

var (
	ErrAppointmentNotFound   = errors.New("appointment not found")
	ErrInvalidAppointment    = errors.New("invalid appointment payload")
	ErrInvalidStatusChange   = errors.New("invalid appointment status transition")
)

var validStatuses = map[string]bool{
	StatusScheduled:  true,
	StatusConfirmed:  true,
	StatusInProgress: true,
	StatusCompleted:  true,
	StatusCancelled:  true,
}

var allowedTransitions = map[string]map[string]bool{
	StatusScheduled: {
		StatusConfirmed: true,
		StatusCancelled: true,
	},
	StatusConfirmed: {
		StatusInProgress: true,
		StatusCancelled:  true,
	},
	StatusInProgress: {
		StatusCompleted: true,
		StatusCancelled: true,
	},
	StatusCompleted: {},
	StatusCancelled: {},
}

// AppointmentSummary aggregates appointment counts across lifecycle states.
type AppointmentSummary struct {
	Total       int            `json:"total"`
	ByStatus    map[string]int `json:"by_status"`
	Upcoming    int            `json:"upcoming"`
	Unassigned  int            `json:"unassigned"`
}

// CreateAppointmentInput captures validated creation fields.
type CreateAppointmentInput struct {
	VehicleID    uint   `json:"vehicle_id"`
	CustomerID   string `json:"customer_id"`
	TechnicianID string `json:"technician_id"`
	Title        string `json:"title"`
	Notes        string `json:"notes"`
	ScheduledAt  string `json:"scheduled_at"`
}

// UpdateAppointmentInput captures mutable fields on an existing appointment.
type UpdateAppointmentInput struct {
	TechnicianID *string `json:"technician_id,omitempty"`
	Title        *string `json:"title,omitempty"`
	Notes        *string `json:"notes,omitempty"`
	ScheduledAt  *string `json:"scheduled_at,omitempty"`
}

type AppointmentService interface {
	ProcessData() (string, error)
	CreateAppointment(input CreateAppointmentInput) (*models.Appointment, error)
	GetAppointment(id uint) (*models.Appointment, error)
	ListAppointments(filter repository.AppointmentFilter) ([]models.Appointment, error)
	UpdateAppointment(id uint, input UpdateAppointmentInput) (*models.Appointment, error)
	UpdateAppointmentStatus(id uint, nextStatus string) (*models.Appointment, error)
	DeleteAppointment(id uint) error
	GetSummary() (*AppointmentSummary, error)
}

type service struct {
	repo repository.AppointmentRepository
}

func NewAppointmentService(repo repository.AppointmentRepository) AppointmentService {
	return &service{
		repo: repo,
	}
}

func (s *service) ProcessData() (string, error) {
	data, err := s.repo.GetData()
	if err != nil {
		return "", fmt.Errorf("failed: %w", err)
	}
	return fmt.Sprintf("Processed: %s", data), nil
}

func (s *service) CreateAppointment(input CreateAppointmentInput) (*models.Appointment, error) {
	title := strings.TrimSpace(input.Title)
	customerID := strings.TrimSpace(input.CustomerID)
	scheduledAt := strings.TrimSpace(input.ScheduledAt)

	if input.VehicleID == 0 {
		return nil, fmt.Errorf("%w: vehicle_id is required", ErrInvalidAppointment)
	}
	if customerID == "" {
		return nil, fmt.Errorf("%w: customer_id is required", ErrInvalidAppointment)
	}
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidAppointment)
	}
	if _, err := parseScheduleTime(scheduledAt); err != nil {
		return nil, fmt.Errorf("%w: scheduled_at must be RFC3339 or YYYY-MM-DD", ErrInvalidAppointment)
	}

	appt := &models.Appointment{
		VehicleID:    input.VehicleID,
		CustomerID:   customerID,
		TechnicianID: strings.TrimSpace(input.TechnicianID),
		Title:        title,
		Notes:        strings.TrimSpace(input.Notes),
		Status:       StatusScheduled,
		ScheduledAt:  scheduledAt,
	}

	if err := s.repo.Create(appt); err != nil {
		return nil, fmt.Errorf("create appointment: %w", err)
	}
	return appt, nil
}

func (s *service) GetAppointment(id uint) (*models.Appointment, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidAppointment)
	}
	appt, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if appt == nil {
		return nil, ErrAppointmentNotFound
	}
	return appt, nil
}

func (s *service) ListAppointments(filter repository.AppointmentFilter) ([]models.Appointment, error) {
	if filter.Status != "" && !validStatuses[filter.Status] {
		return nil, fmt.Errorf("%w: unknown status %q", ErrInvalidAppointment, filter.Status)
	}
	return s.repo.List(filter)
}

func (s *service) UpdateAppointment(id uint, input UpdateAppointmentInput) (*models.Appointment, error) {
	appt, err := s.GetAppointment(id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		trimmed := strings.TrimSpace(*input.Title)
		if trimmed == "" {
			return nil, fmt.Errorf("%w: title cannot be empty", ErrInvalidAppointment)
		}
		appt.Title = trimmed
	}
	if input.Notes != nil {
		appt.Notes = strings.TrimSpace(*input.Notes)
	}
	if input.TechnicianID != nil {
		appt.TechnicianID = strings.TrimSpace(*input.TechnicianID)
	}
	if input.ScheduledAt != nil {
		trimmed := strings.TrimSpace(*input.ScheduledAt)
		if _, err := parseScheduleTime(trimmed); err != nil {
			return nil, fmt.Errorf("%w: scheduled_at must be RFC3339 or YYYY-MM-DD", ErrInvalidAppointment)
		}
		appt.ScheduledAt = trimmed
	}

	if err := s.repo.Update(appt); err != nil {
		return nil, fmt.Errorf("update appointment: %w", err)
	}
	return appt, nil
}

func (s *service) UpdateAppointmentStatus(id uint, nextStatus string) (*models.Appointment, error) {
	nextStatus = strings.TrimSpace(strings.ToLower(nextStatus))
	if !validStatuses[nextStatus] {
		return nil, fmt.Errorf("%w: invalid status %q", ErrInvalidAppointment, nextStatus)
	}

	appt, err := s.GetAppointment(id)
	if err != nil {
		return nil, err
	}

	if appt.Status == nextStatus {
		return appt, nil
	}
	if !allowedTransitions[appt.Status][nextStatus] {
		return nil, fmt.Errorf("%w: cannot move from %q to %q", ErrInvalidStatusChange, appt.Status, nextStatus)
	}

	appt.Status = nextStatus
	if err := s.repo.Update(appt); err != nil {
		return nil, fmt.Errorf("update appointment status: %w", err)
	}
	return appt, nil
}

func (s *service) DeleteAppointment(id uint) error {
	if id == 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidAppointment)
	}
	if err := s.repo.Delete(id); err != nil {
		return ErrAppointmentNotFound
	}
	return nil
}

func (s *service) GetSummary() (*AppointmentSummary, error) {
	appointments, err := s.repo.List(repository.AppointmentFilter{})
	if err != nil {
		return nil, err
	}

	summary := &AppointmentSummary{
		Total: len(appointments),
		ByStatus: map[string]int{
			StatusScheduled:  0,
			StatusConfirmed:  0,
			StatusInProgress: 0,
			StatusCompleted:  0,
			StatusCancelled:  0,
		},
	}

	now := time.Now().UTC()
	for _, a := range appointments {
		summary.ByStatus[a.Status]++
		if strings.TrimSpace(a.TechnicianID) == "" && a.Status != StatusCompleted && a.Status != StatusCancelled {
			summary.Unassigned++
		}
		if a.Status == StatusScheduled || a.Status == StatusConfirmed {
			if t, err := parseScheduleTime(a.ScheduledAt); err == nil && !t.Before(now.Truncate(24*time.Hour)) {
				summary.Upcoming++
			}
		}
	}

	return summary, nil
}

func parseScheduleTime(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, errors.New("empty timestamp")
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported date format: %s", raw)
}
