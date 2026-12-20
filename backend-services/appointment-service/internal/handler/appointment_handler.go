package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/makabas/appointment-service/internal/repository"
	"github.com/makabas/appointment-service/internal/service"
)

type AppointmentHandler struct {
	srv service.AppointmentService
}

func NewAppointmentHandler(srv service.AppointmentService) *AppointmentHandler {
	return &AppointmentHandler{
		srv: srv,
	}
}

func (h *AppointmentHandler) GetData(c echo.Context) error {
	info, err := h.srv.ProcessData()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{
		"info": info,
	})
}

func (h *AppointmentHandler) CreateAppointment(c echo.Context) error {
	var input service.CreateAppointmentInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	appt, err := h.srv.CreateAppointment(input)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(http.StatusCreated, appt)
}

func (h *AppointmentHandler) ListAppointments(c echo.Context) error {
	filter := repository.AppointmentFilter{
		CustomerID:   c.QueryParam("customer_id"),
		TechnicianID: c.QueryParam("technician_id"),
		Status:       c.QueryParam("status"),
	}

	if vID := c.QueryParam("vehicle_id"); vID != "" {
		parsed, err := strconv.ParseUint(vID, 10, 32)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid vehicle_id query parameter")
		}
		filter.VehicleID = uint(parsed)
	}

	appointments, err := h.srv.ListAppointments(filter)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(http.StatusOK, appointments)
}

func (h *AppointmentHandler) GetAppointment(c echo.Context) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}

	appt, err := h.srv.GetAppointment(id)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(http.StatusOK, appt)
}

func (h *AppointmentHandler) UpdateAppointment(c echo.Context) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}

	var input service.UpdateAppointmentInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	appt, err := h.srv.UpdateAppointment(id, input)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(http.StatusOK, appt)
}

func (h *AppointmentHandler) UpdateAppointmentStatus(c echo.Context) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	appt, err := h.srv.UpdateAppointmentStatus(id, req.Status)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(http.StatusOK, appt)
}

func (h *AppointmentHandler) DeleteAppointment(c echo.Context) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.srv.DeleteAppointment(id); err != nil {
		return mapServiceError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *AppointmentHandler) GetSummary(c echo.Context) error {
	summary, err := h.srv.GetSummary()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, summary)
}

func (h *AppointmentHandler) RegisterRoutes(e *echo.Echo) {
	e.GET("/health", h.Health)
	e.GET("/api/v1/appointment", h.GetData)

	group := e.Group("/api/v1/appointment")
	group.GET("/summary", h.GetSummary)
	group.GET("/list", h.ListAppointments)
	group.POST("", h.CreateAppointment)
	group.GET("/:id", h.GetAppointment)
	group.PUT("/:id", h.UpdateAppointment)
	group.PATCH("/:id/status", h.UpdateAppointmentStatus)
	group.DELETE("/:id", h.DeleteAppointment)
}

// Health is used by the Consul health check configured in internal/discovery.
func (h *AppointmentHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func parseIDParam(c echo.Context, name string) (uint, error) {
	parsed, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil || parsed == 0 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid appointment id")
	}
	return uint(parsed), nil
}

func mapServiceError(err error) error {
	switch {
	case errors.Is(err, service.ErrAppointmentNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidAppointment):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrInvalidStatusChange):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
}
