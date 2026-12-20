package repository

import (
	"errors"

	"github.com/makabas/appointment-service/internal/models"
	"gorm.io/gorm"
)

// AppointmentFilter holds optional query filters for listing appointments.
type AppointmentFilter struct {
	VehicleID    uint
	CustomerID   string
	TechnicianID string
	Status       string
}

type AppointmentRepository interface {
	GetData() (string, error)
	Create(appt *models.Appointment) error
	GetByID(id uint) (*models.Appointment, error)
	List(filter AppointmentFilter) ([]models.Appointment, error)
	Update(appt *models.Appointment) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewAppointmentRepository(db *gorm.DB) AppointmentRepository {
	return &repository{db: db}
}

func (r *repository) GetData() (string, error) {
	return "appointment data", nil
}

func (r *repository) Create(appt *models.Appointment) error {
	return r.db.Create(appt).Error
}

func (r *repository) GetByID(id uint) (*models.Appointment, error) {
	var appt models.Appointment
	err := r.db.First(&appt, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &appt, nil
}

func (r *repository) List(filter AppointmentFilter) ([]models.Appointment, error) {
	var appointments []models.Appointment
	q := r.db.Model(&models.Appointment{})

	if filter.VehicleID != 0 {
		q = q.Where("vehicle_id = ?", filter.VehicleID)
	}
	if filter.CustomerID != "" {
		q = q.Where("customer_id = ?", filter.CustomerID)
	}
	if filter.TechnicianID != "" {
		q = q.Where("technician_id = ?", filter.TechnicianID)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	if err := q.Order("scheduled_at ASC, id DESC").Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *repository) Update(appt *models.Appointment) error {
	return r.db.Save(appt).Error
}

func (r *repository) Delete(id uint) error {
	res := r.db.Delete(&models.Appointment{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
