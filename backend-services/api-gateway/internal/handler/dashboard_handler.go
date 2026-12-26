package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/makabas/shared/pkg/discovery"
)

var chartPalette = []string{"#F5A623", "#646669", "#D1D0C5", "#ca4754", "#3B82F6"}

type CustomerSummary struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type VehicleSummary struct {
	ID          uint             `json:"id"`
	Make        string           `json:"make"`
	Model       string           `json:"model"`
	Year        int              `json:"year"`
	Color       string           `json:"color"`
	PlateNumber string           `json:"plate_number"`
	ImageURL    string           `json:"image_url,omitempty"`
	Customer    *CustomerSummary `json:"customer,omitempty"`
	HasBilling  bool             `json:"has_billing"`
}

type MakeSlice struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
	Fill  string `json:"fill"`
}

type TimeSeriesItem struct {
	Name     string  `json:"name"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
}

type BillingSummaryItem struct {
	ID            string           `json:"id"`
	VehicleID     uint             `json:"vehicle_id"`
	TotalExpenses float64          `json:"total_expenses"`
	TotalAdvances float64          `json:"total_advances"`
	BalanceDue    float64          `json:"balance_due"`
	Expenses      []map[string]any `json:"expenses"`
	Advances      []map[string]any `json:"advances"`
	CreatedAt     string           `json:"created_at"`
}

type BillingAnalyticsPayload struct {
	Range             string               `json:"range"`
	TotalRevenue      float64              `json:"total_revenue"`
	TotalAdvances     float64              `json:"total_advances"`
	TotalBalance      float64              `json:"total_balance"`
	ActiveCycles      int                  `json:"active_cycles"`
	SettledCycles     int                  `json:"settled_cycles"`
	CollectionRate    float64              `json:"collection_rate"`
	BillingVehicleIDs []uint               `json:"billing_vehicle_ids"`
	Series            []TimeSeriesItem     `json:"series"`
	Billings          []BillingSummaryItem `json:"billings"`
}

type DashboardStats struct {
	Revenue        float64 `json:"revenue"`
	Advances       float64 `json:"advances"`
	Balance        float64 `json:"balance"`
	ActiveCycles   int     `json:"active_cycles"`
	SettledCycles  int     `json:"settled_cycles"`
	CollectionRate float64 `json:"collection_rate"`
	TotalVehicles  int     `json:"total_vehicles"`
}

type DashboardOverview struct {
	Range        string               `json:"range"`
	Stats        DashboardStats       `json:"stats"`
	Series       []TimeSeriesItem     `json:"series"`
	Distribution []MakeSlice          `json:"distribution"`
	Vehicles     []VehicleSummary     `json:"vehicles"`
	Billings     []BillingSummaryItem `json:"billings"`
}

type ProfilePayload struct {
	ID       string           `json:"id"`
	Email    string           `json:"email"`
	Name     string           `json:"name"`
	Phone    string           `json:"phone"`
	ImageURL string           `json:"image_url"`
	Vehicles []VehicleSummary `json:"vehicles"`
}

type ProfileSummaryResponse struct {
	Profile  ProfilePayload                `json:"profile"`
	Billings map[uint]*BillingSummaryItem  `json:"billings"`
}

// DashboardHandler implements Backend-for-Frontend (BFF) aggregation endpoints
// in Go so the Next.js frontend performs a single request without client-side
// N+1 fetches or heavy analytics math.
type DashboardHandler struct {
	resolver        *discovery.Resolver
	billingRestBase string
	httpClient      *http.Client
}

func NewDashboardHandler(resolver *discovery.Resolver, billingRestBase string, httpClient *http.Client) *DashboardHandler {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 8 * time.Second}
	}
	return &DashboardHandler{
		resolver:        resolver,
		billingRestBase: billingRestBase,
		httpClient:      httpClient,
	}
}

func (h *DashboardHandler) GetOverview(c echo.Context) error {
	ctx := c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	timeRange := c.QueryParam("range")
	if timeRange == "" {
		timeRange = "monthly"
	}

	iamTarget, err := h.resolver.Resolve("iam-service")
	if err != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "iam service unavailable")
	}

	var (
		vehicles  []VehicleSummary
		analytics BillingAnalyticsPayload
		vehErr    error
		billErr   error
		wg        sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		vehErr = h.fetchJSON(ctx, iamTarget.URL("http")+"/api/v1/vehicles", authHeader, &vehicles)
	}()
	go func() {
		defer wg.Done()
		analyticsURL := h.billingRestBase + "/api/v1/internal/analytics?range=" + url.QueryEscape(timeRange)
		billErr = h.fetchJSON(ctx, analyticsURL, authHeader, &analytics)
	}()
	wg.Wait()

	if vehErr != nil && billErr != nil {
		return echo.NewHTTPError(http.StatusBadGateway, fmt.Sprintf("failed to aggregate dashboard: %v", vehErr))
	}

	billingSet := make(map[uint]bool, len(analytics.BillingVehicleIDs))
	for _, vid := range analytics.BillingVehicleIDs {
		billingSet[vid] = true
	}
	for i := range vehicles {
		vehicles[i].HasBilling = billingSet[vehicles[i].ID]
	}

	overview := DashboardOverview{
		Range: analytics.Range,
		Stats: DashboardStats{
			Revenue:        analytics.TotalRevenue,
			Advances:       analytics.TotalAdvances,
			Balance:        analytics.TotalBalance,
			ActiveCycles:   analytics.ActiveCycles,
			SettledCycles:  analytics.SettledCycles,
			CollectionRate: analytics.CollectionRate,
			TotalVehicles:  len(vehicles),
		},
		Series:       analytics.Series,
		Distribution: computeMakeDistribution(vehicles),
		Vehicles:     vehicles,
		Billings:     analytics.Billings,
	}
	if overview.Range == "" {
		overview.Range = timeRange
	}
	if overview.Series == nil {
		overview.Series = []TimeSeriesItem{}
	}
	if overview.Vehicles == nil {
		overview.Vehicles = []VehicleSummary{}
	}
	if overview.Billings == nil {
		overview.Billings = []BillingSummaryItem{}
	}

	return c.JSON(http.StatusOK, overview)
}

func (h *DashboardHandler) GetProfileSummary(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "profile id is required")
	}

	ctx := c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")

	iamTarget, err := h.resolver.Resolve("iam-service")
	if err != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "iam service unavailable")
	}

	var profile ProfilePayload
	if err := h.fetchJSON(ctx, iamTarget.URL("http")+"/api/v1/profile/"+url.PathEscape(id), authHeader, &profile); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "profile not found")
	}

	var allBillings []BillingSummaryItem
	_ = h.fetchJSON(ctx, h.billingRestBase+"/api/v1/internal/billings", authHeader, &allBillings)

	vehicleSet := make(map[uint]bool, len(profile.Vehicles))
	for _, v := range profile.Vehicles {
		vehicleSet[v.ID] = true
	}

	billingsMap := make(map[uint]*BillingSummaryItem)
	for i := range allBillings {
		b := allBillings[i]
		if vehicleSet[b.VehicleID] {
			copyItem := b
			billingsMap[b.VehicleID] = &copyItem
		}
	}

	return c.JSON(http.StatusOK, ProfileSummaryResponse{
		Profile:  profile,
		Billings: billingsMap,
	})
}

func (h *DashboardHandler) fetchJSON(ctx context.Context, targetURL, authHeader string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("upstream %s returned %d", targetURL, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func computeMakeDistribution(vehicles []VehicleSummary) []MakeSlice {
	counts := make(map[string]int)
	for _, v := range vehicles {
		makeName := v.Make
		if makeName == "" {
			makeName = "Unknown"
		}
		counts[makeName]++
	}

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	slices := make([]MakeSlice, 0, len(keys))
	for i, name := range keys {
		slices = append(slices, MakeSlice{
			Name:  name,
			Value: counts[name],
			Fill:  chartPalette[i%len(chartPalette)],
		})
	}
	return slices
}
