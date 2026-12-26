package handler

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	billingpb "github.com/makabas/shared/pkg/pb/billing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BillingHandler struct {
	billingClient   billingpb.BillingServiceClient
	billingRestBase string
	httpClient      *http.Client
}

func NewBillingHandler(billingServiceAddr string, billingRestBase string) *BillingHandler {
	conn, err := grpc.Dial(billingServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil
	}
	return NewBillingHandlerWithClient(billingpb.NewBillingServiceClient(conn), billingRestBase, &http.Client{
		Timeout: 10 * time.Second,
	})
}

// NewBillingHandlerWithClient constructs a BillingHandler with injected dependencies for testing.
func NewBillingHandlerWithClient(client billingpb.BillingServiceClient, billingRestBase string, httpClient *http.Client) *BillingHandler {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &BillingHandler{
		billingClient:   client,
		billingRestBase: billingRestBase,
		httpClient:      httpClient,
	}
}

func (h *BillingHandler) GetBilling(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}

	res, err := h.billingClient.GetBilling(context.Background(), &billingpb.GetBillingRequest{
		VehicleId: uint32(vehicleID),
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Billing not found")
	}

	return c.JSON(http.StatusOK, res)
}

// GetAllBillings proxies to the billing-service internal REST monitoring endpoint.
func (h *BillingHandler) GetAllBillings(c echo.Context) error {
	return h.proxyREST(c, h.billingRestBase+"/api/v1/internal/billings", echo.MIMEApplicationJSON)
}

// GetAnalytics proxies to the billing-service time-series analytics endpoint.
func (h *BillingHandler) GetAnalytics(c echo.Context) error {
	target := h.billingRestBase + "/api/v1/internal/analytics"
	if r := c.QueryParam("range"); r != "" {
		target += "?range=" + url.QueryEscape(r)
	}
	return h.proxyREST(c, target, echo.MIMEApplicationJSON)
}

// GetLetterhead proxies to the server-rendered Makabasla letterhead HTML endpoint.
func (h *BillingHandler) GetLetterhead(c echo.Context) error {
	return h.proxyREST(c, h.billingRestBase+"/api/v1/internal/letterhead", echo.MIMETextHTMLCharsetUTF8)
}

// GetInvoice proxies to the server-rendered vehicle invoice HTML endpoint.
func (h *BillingHandler) GetInvoice(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}
	target := h.billingRestBase + "/api/v1/internal/invoice/" + strconv.FormatUint(vehicleID, 10)
	if plate := c.QueryParam("plate"); plate != "" {
		target += "?plate=" + url.QueryEscape(plate)
	}
	return h.proxyREST(c, target, echo.MIMETextHTMLCharsetUTF8)
}

func (h *BillingHandler) proxyREST(c echo.Context, targetURL, fallbackContentType string) error {
	resp, err := h.httpClient.Get(targetURL)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "billing service unavailable")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to read billing response")
	}

	contentType := resp.Header.Get(echo.HeaderContentType)
	if contentType == "" {
		contentType = fallbackContentType
	}
	return c.Blob(resp.StatusCode, contentType, body)
}

func (h *BillingHandler) StartBilling(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}

	res, err := h.billingClient.CreateBilling(context.Background(), &billingpb.CreateBillingRequest{
		VehicleId: uint32(vehicleID),
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, res)
}

func (h *BillingHandler) AddExpense(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}

	var req struct {
		Date        string  `json:"date"`
		Description string  `json:"description"`
		Amount      float64 `json:"amount"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := h.billingClient.AddExpense(context.Background(), &billingpb.AddExpenseRequest{
		VehicleId:   uint32(vehicleID),
		Date:        req.Date,
		Description: req.Description,
		Amount:      req.Amount,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, res)
}

func (h *BillingHandler) AddAdvance(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}

	var req struct {
		Date        string  `json:"date"`
		Description string  `json:"description"`
		Amount      float64 `json:"amount"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := h.billingClient.AddAdvance(context.Background(), &billingpb.AddAdvanceRequest{
		VehicleId:   uint32(vehicleID),
		Date:        req.Date,
		Description: req.Description,
		Amount:      req.Amount,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, res)
}

func (h *BillingHandler) DeleteBilling(c echo.Context) error {
	vehicleID, err := strconv.ParseUint(c.Param("vehicleId"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle ID")
	}

	res, err := h.billingClient.DeleteBilling(context.Background(), &billingpb.DeleteBillingRequest{
		VehicleId: uint32(vehicleID),
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, res)
}
