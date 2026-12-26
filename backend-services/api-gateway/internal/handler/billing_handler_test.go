package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	billingpb "github.com/makabas/shared/pkg/pb/billing"
	"google.golang.org/grpc"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type mockBillingGRPCClient struct {
	getBillingErr error
	billing       *billingpb.Billing
}

func (m *mockBillingGRPCClient) GetBilling(_ context.Context, in *billingpb.GetBillingRequest, _ ...grpc.CallOption) (*billingpb.Billing, error) {
	if m.getBillingErr != nil {
		return nil, m.getBillingErr
	}
	return m.billing, nil
}
func (m *mockBillingGRPCClient) CreateBilling(_ context.Context, in *billingpb.CreateBillingRequest, _ ...grpc.CallOption) (*billingpb.Billing, error) {
	return &billingpb.Billing{Id: "bill-created", VehicleId: in.VehicleId}, nil
}
func (m *mockBillingGRPCClient) AddExpense(_ context.Context, in *billingpb.AddExpenseRequest, _ ...grpc.CallOption) (*billingpb.Billing, error) {
	return &billingpb.Billing{Id: "bill-1", VehicleId: in.VehicleId, TotalExpenses: in.Amount, BalanceDue: in.Amount}, nil
}
func (m *mockBillingGRPCClient) AddAdvance(_ context.Context, in *billingpb.AddAdvanceRequest, _ ...grpc.CallOption) (*billingpb.Billing, error) {
	return &billingpb.Billing{Id: "bill-1", VehicleId: in.VehicleId, TotalAdvances: in.Amount}, nil
}
func (m *mockBillingGRPCClient) DeleteBilling(_ context.Context, _ *billingpb.DeleteBillingRequest, _ ...grpc.CallOption) (*billingpb.DeleteResponse, error) {
	return &billingpb.DeleteResponse{Success: true}, nil
}

func TestBillingHandler_GRPCAndRESTRoutes(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			mkResp := func(code int, ct, body string) *http.Response {
				return &http.Response{
					StatusCode: code,
					Header:     http.Header{"Content-Type": []string{ct}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}
			}
			switch r.URL.Path {
			case "/api/v1/internal/billings":
				return mkResp(http.StatusOK, "application/json", `[{"id":"b1","vehicle_id":7}]`), nil
			case "/api/v1/internal/analytics":
				return mkResp(http.StatusOK, "application/json", `{"range":"`+r.URL.Query().Get("range")+`","total_revenue":5000}`), nil
			case "/api/v1/internal/letterhead":
				return mkResp(http.StatusOK, "text/html; charset=utf-8", `<html><body>MAKABASLA LETTERHEAD</body></html>`), nil
			case "/api/v1/internal/invoice/7":
				return mkResp(http.StatusOK, "text/html; charset=utf-8", `<html><body>INVOICE `+r.URL.Query().Get("plate")+`</body></html>`), nil
			default:
				return mkResp(http.StatusNotFound, "text/plain", "not found"), nil
			}
		}),
	}

	mockClient := &mockBillingGRPCClient{
		billing: &billingpb.Billing{Id: "bill-7", VehicleId: 7, TotalExpenses: 5000, BalanceDue: 3000},
	}
	h := NewBillingHandlerWithClient(mockClient, "http://billing-service:8089", httpClient)

	e := echo.New()
	e.GET("/api/billing/internal/billings", h.GetAllBillings)
	e.GET("/api/billing/analytics", h.GetAnalytics)
	e.GET("/api/billing/letterhead", h.GetLetterhead)
	e.GET("/api/billing/:vehicleId/invoice", h.GetInvoice)
	e.GET("/api/billing/:vehicleId", h.GetBilling)
	e.POST("/api/billing/:vehicleId", h.StartBilling)
	e.POST("/api/billing/:vehicleId/expense", h.AddExpense)
	e.POST("/api/billing/:vehicleId/advance", h.AddAdvance)
	e.DELETE("/api/billing/:vehicleId", h.DeleteBilling)

	// GET billing
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/7", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "bill-7") {
		t.Fatalf("GetBilling=%d %s", rec.Code, rec.Body.String())
	}

	// Bad vehicleId
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/abc", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}

	// Start billing
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/billing/7", nil))
	if rec.Code != http.StatusCreated {
		t.Errorf("StartBilling=%d", rec.Code)
	}

	// Add expense
	req := httptest.NewRequest(http.MethodPost, "/api/billing/7/expense", bytes.NewBufferString(`{"date":"2026-12-28","description":"Oil","amount":1200}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "1200") {
		t.Errorf("AddExpense=%d %s", rec.Code, rec.Body.String())
	}

	// Add advance
	req = httptest.NewRequest(http.MethodPost, "/api/billing/7/advance", bytes.NewBufferString(`{"date":"2026-12-28","description":"Deposit","amount":500}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "500") {
		t.Errorf("AddAdvance=%d %s", rec.Code, rec.Body.String())
	}

	// Delete billing
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/billing/7", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("DeleteBilling=%d", rec.Code)
	}

	// Analytics proxy
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/analytics?range=yearly", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"range":"yearly"`) {
		t.Errorf("GetAnalytics=%d %s", rec.Code, rec.Body.String())
	}

	// Letterhead HTML proxy
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/letterhead", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "MAKABASLA LETTERHEAD") {
		t.Errorf("GetLetterhead=%d %s", rec.Code, rec.Body.String())
	}

	// Invoice HTML proxy
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/7/invoice?plate=CAB-1234", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "CAB-1234") {
		t.Errorf("GetInvoice=%d %s", rec.Code, rec.Body.String())
	}

	// Not found gRPC error maps to 404
	mockClient.getBillingErr = errors.New("not found")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/billing/7", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 on missing billing, got %d", rec.Code)
	}
}
