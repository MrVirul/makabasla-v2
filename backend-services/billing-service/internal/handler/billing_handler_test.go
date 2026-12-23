package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/billing-service/internal/invoice"
	"github.com/makabas/billing-service/internal/models"
	"github.com/makabas/billing-service/internal/service"
	billingpb "github.com/makabas/shared/pkg/pb/billing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeBillingService struct {
	byVehicle map[uint]*models.Billing
}

func (f *fakeBillingService) GetBillingByVehicleID(vehicleID uint) (*models.Billing, error) {
	return f.byVehicle[vehicleID], nil
}
func (f *fakeBillingService) CreateBilling(vehicleID uint) (*models.Billing, error) {
	b := &models.Billing{ID: "b-new", VehicleID: vehicleID}
	f.byVehicle[vehicleID] = b
	return b, nil
}
func (f *fakeBillingService) AddExpense(vehicleID uint, date, desc string, amount float64) (*models.Billing, error) {
	b := f.byVehicle[vehicleID]
	if b == nil {
		b = &models.Billing{ID: "b-auto", VehicleID: vehicleID}
		f.byVehicle[vehicleID] = b
	}
	b.Expenses = append(b.Expenses, models.Expense{ID: "e1", Date: date, Description: desc, Amount: amount})
	b.TotalExpenses += amount
	b.BalanceDue = b.TotalExpenses - b.TotalAdvances
	return b, nil
}
func (f *fakeBillingService) AddAdvance(vehicleID uint, date, desc string, amount float64) (*models.Billing, error) {
	b := f.byVehicle[vehicleID]
	if b == nil {
		b = &models.Billing{ID: "b-auto", VehicleID: vehicleID}
		f.byVehicle[vehicleID] = b
	}
	b.Advances = append(b.Advances, models.Advance{ID: "a1", Date: date, Description: desc, Amount: amount})
	b.TotalAdvances += amount
	b.BalanceDue = b.TotalExpenses - b.TotalAdvances
	return b, nil
}
func (f *fakeBillingService) GetAllBillings() ([]models.Billing, error) {
	var all []models.Billing
	for _, b := range f.byVehicle {
		all = append(all, *b)
	}
	return all, nil
}
func (f *fakeBillingService) DeleteBillingByVehicleID(vehicleID uint) error {
	delete(f.byVehicle, vehicleID)
	return nil
}

func TestBillingGRPCHandler(t *testing.T) {
	svc := &fakeBillingService{byVehicle: map[uint]*models.Billing{}}
	h := NewBillingHandler(svc)
	ctx := context.Background()

	// NotFound when missing
	if _, err := h.GetBilling(ctx, &billingpb.GetBillingRequest{VehicleId: 99}); status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}

	created, err := h.CreateBilling(ctx, &billingpb.CreateBillingRequest{VehicleId: 1})
	if err != nil || created.VehicleId != 1 {
		t.Fatalf("CreateBilling failed: %+v, %v", created, err)
	}

	expRes, err := h.AddExpense(ctx, &billingpb.AddExpenseRequest{
		VehicleId:   1,
		Date:        "2026-12-28",
		Description: "Clutch Kit",
		Amount:      45000,
	})
	if err != nil || expRes.TotalExpenses != 45000 || len(expRes.Expenses) != 1 {
		t.Fatalf("AddExpense unexpected: %+v, %v", expRes, err)
	}

	advRes, err := h.AddAdvance(ctx, &billingpb.AddAdvanceRequest{
		VehicleId:   1,
		Date:        "2026-12-28",
		Description: "Cash Advance",
		Amount:      20000,
	})
	if err != nil || advRes.BalanceDue != 25000 {
		t.Fatalf("AddAdvance unexpected: %+v, %v", advRes, err)
	}

	delRes, err := h.DeleteBilling(ctx, &billingpb.DeleteBillingRequest{VehicleId: 1})
	if err != nil || !delRes.Success {
		t.Fatalf("DeleteBilling failed: %+v, %v", delRes, err)
	}
}

func TestBillingRestHandler(t *testing.T) {
	svc := &fakeBillingService{
		byVehicle: map[uint]*models.Billing{
			12: {
				ID:            "bill-12",
				VehicleID:     12,
				TotalExpenses: 800,
				TotalAdvances: 300,
				BalanceDue:    500,
			},
		},
	}
	renderer, err := invoice.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	e := echo.New()
	NewRestHandler(svc, renderer).RegisterRoutes(e)

	// Health
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health=%d", rec.Code)
	}

	// Analytics
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internal/analytics?range=weekly", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("analytics=%d", rec.Code)
	}
	var analytics service.BillingAnalytics
	if err := json.Unmarshal(rec.Body.Bytes(), &analytics); err != nil {
		t.Fatalf("decode analytics: %v", err)
	}
	if analytics.TotalRevenue != 800 || len(analytics.Series) != 7 {
		t.Errorf("unexpected analytics: %+v", analytics)
	}

	// Letterhead HTML
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internal/letterhead", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "MAKABASLA") {
		t.Errorf("unexpected letterhead response: %d", rec.Code)
	}

	// Invoice HTML (found)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internal/invoice/12?plate=KQ-9999", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "KQ-9999") {
		t.Errorf("unexpected invoice response: %d", rec.Code)
	}

	// Invoice HTML (not found)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internal/invoice/999", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
