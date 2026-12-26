package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/shared/pkg/discovery"
)

func TestDashboardHandler_GetOverviewAndProfileSummary(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			jsonResp := func(code int, body string) *http.Response {
				return &http.Response{
					StatusCode: code,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}
			}
			switch r.URL.Path {
			case "/api/v1/vehicles":
				return jsonResp(http.StatusOK, `[
					{"id":1,"make":"Land Rover","model":"Defender 110","year":2014,"color":"Green","plate_number":"WP KX-1001"},
					{"id":2,"make":"Toyota","model":"Land Cruiser","year":2018,"color":"White","plate_number":"WP KX-2002"},
					{"id":3,"make":"Land Rover","model":"Discovery","year":2016,"color":"Black","plate_number":"WP KX-3003"}
				]`), nil
			case "/api/v1/profile/cust-1":
				return jsonResp(http.StatusOK, `{
					"id":"cust-1","email":"owner@example.com","name":"Nimal","phone":"0771234567",
					"vehicles":[{"id":1,"make":"Land Rover","model":"Defender 110","year":2014,"color":"Green","plate_number":"WP KX-1001"}]
				}`), nil
			case "/api/v1/internal/analytics":
				return jsonResp(http.StatusOK, `{
					"range":"weekly",
					"total_revenue":150000,
					"total_advances":90000,
					"total_balance":60000,
					"active_cycles":1,
					"settled_cycles":0,
					"collection_rate":60,
					"billing_vehicle_ids":[1],
					"series":[{"name":"Mon","income":90000,"expenses":150000}],
					"billings":[{"id":"b1","vehicle_id":1,"total_expenses":150000,"total_advances":90000,"balance_due":60000}]
				}`), nil
			case "/api/v1/internal/billings":
				return jsonResp(http.StatusOK, `[
					{"id":"b1","vehicle_id":1,"total_expenses":150000,"total_advances":90000,"balance_due":60000},
					{"id":"b9","vehicle_id":99,"total_expenses":10000,"total_advances":10000,"balance_due":0}
				]`), nil
			default:
				return jsonResp(http.StatusNotFound, `{"error":"not found"}`), nil
			}
		}),
	}

	resolver := discovery.NewResolver(nil, map[string]string{
		"iam-service": "iam-service:8084",
	})
	h := NewDashboardHandler(resolver, "http://billing-service:8089", httpClient)

	e := echo.New()
	e.GET("/api/dashboard/overview", h.GetOverview)
	e.GET("/api/profile/:id/summary", h.GetProfileSummary)

	// 1. Dashboard Overview
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dashboard/overview?range=weekly", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}

	var ov DashboardOverview
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if ov.Stats.TotalVehicles != 3 || ov.Stats.Revenue != 150000 || ov.Stats.ActiveCycles != 1 {
		t.Errorf("unexpected stats: %+v", ov.Stats)
	}
	if !ov.Vehicles[0].HasBilling || ov.Vehicles[1].HasBilling {
		t.Errorf("expected only vehicle 1 to have billing: %+v", ov.Vehicles)
	}
	if len(ov.Distribution) != 2 || ov.Distribution[0].Name != "Land Rover" || ov.Distribution[0].Value != 2 {
		t.Errorf("unexpected make distribution: %+v", ov.Distribution)
	}

	// 2. Profile Summary
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/profile/cust-1/summary", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("profile summary status=%d body=%s", rec.Code, rec.Body.String())
	}
	var prof ProfileSummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &prof); err != nil {
		t.Fatalf("decode profile summary: %v", err)
	}
	if prof.Profile.ID != "cust-1" || len(prof.Billings) != 1 || prof.Billings[1] == nil {
		t.Errorf("unexpected profile summary: %+v", prof)
	}

	// 3. Missing profile -> 404
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/profile/missing/summary", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown profile, got %d", rec.Code)
	}
}
