package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/makabas/billing-service/internal/invoice"
	"github.com/makabas/billing-service/internal/service"
)

// RestHandler exposes internal REST endpoints for diagnostics, analytics,
// and server-rendered invoice/letterhead HTML documents.
type RestHandler struct {
	srv      service.BillingService
	renderer *invoice.Renderer
	nowFunc  func() time.Time
}

func NewRestHandler(srv service.BillingService, renderer *invoice.Renderer) *RestHandler {
	return &RestHandler{
		srv:      srv,
		renderer: renderer,
		nowFunc:  time.Now,
	}
}

func (h *RestHandler) RegisterRoutes(e *echo.Echo) {
	e.GET("/health", h.Health)
	e.GET("/api/v1/internal/billings", h.GetAllBillings)
	e.GET("/api/v1/internal/analytics", h.GetAnalytics)
	e.GET("/api/v1/internal/letterhead", h.RenderLetterhead)
	e.GET("/api/v1/internal/invoice/:vehicleId", h.RenderInvoice)
}

func (h *RestHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *RestHandler) GetAllBillings(c echo.Context) error {
	billings, err := h.srv.GetAllBillings()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, billings)
}

func (h *RestHandler) GetAnalytics(c echo.Context) error {
	billings, err := h.srv.GetAllBillings()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	analytics := service.ComputeBillingAnalytics(billings, c.QueryParam("range"), h.nowFunc())
	return c.JSON(http.StatusOK, analytics)
}

func (h *RestHandler) RenderLetterhead(c echo.Context) error {
	if h.renderer == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "document renderer unavailable")
	}
	html, err := h.renderer.RenderLetterhead(h.nowFunc())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.HTML(http.StatusOK, html)
}

func (h *RestHandler) RenderInvoice(c echo.Context) error {
	if h.renderer == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "document renderer unavailable")
	}
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil || vehicleID == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid vehicle id")
	}

	billing, err := h.srv.GetBillingByVehicleID(uint(vehicleID))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if billing == nil {
		return echo.NewHTTPError(http.StatusNotFound, "billing not found")
	}

	plate := c.QueryParam("plate")
	html, err := h.renderer.RenderInvoice(billing, plate, h.nowFunc())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.HTML(http.StatusOK, html)
}
