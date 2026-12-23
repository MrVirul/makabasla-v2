package service

import (
	"testing"
	"time"

	"github.com/makabas/billing-service/internal/models"
)

func TestComputeBillingAnalytics_RangesAndTotals(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	billings := []models.Billing{
		{
			ID:            "b-1",
			VehicleID:     10,
			TotalExpenses: 1000,
			TotalAdvances: 400,
			BalanceDue:    600,
			Expenses: []models.Expense{
				{ID: "e-1", Date: "2026-12-28", Description: "Engine Oil", Amount: 600},
				{ID: "e-2", Date: "2026-12-25", Description: "Filter", Amount: 400},
			},
			Advances: []models.Advance{
				{ID: "a-1", Date: "2026-12-28", Description: "Deposit", Amount: 400},
			},
		},
		{
			ID:            "b-2",
			VehicleID:     20,
			TotalExpenses: 500,
			TotalAdvances: 500,
			BalanceDue:    0,
			Expenses: []models.Expense{
				{ID: "e-3", Date: "2026-11-15", Description: "Alignment", Amount: 500},
			},
			Advances: []models.Advance{
				{ID: "a-2", Date: "2026-11-15", Description: "Full Payment", Amount: 500},
			},
		},
	}

	weekly := ComputeBillingAnalytics(billings, "weekly", now)
	if weekly.Range != "weekly" {
		t.Fatalf("range=%q, want weekly", weekly.Range)
	}
	if len(weekly.Series) != 7 {
		t.Fatalf("weekly series len=%d, want 7", len(weekly.Series))
	}
	if weekly.TotalRevenue != 1500 || weekly.TotalAdvances != 900 || weekly.TotalBalance != 600 {
		t.Errorf("unexpected KPI totals: %+v", weekly)
	}
	if weekly.ActiveCycles != 2 || weekly.SettledCycles != 1 {
		t.Errorf("expected active=2 settled=1, got active=%d settled=%d", weekly.ActiveCycles, weekly.SettledCycles)
	}
	if weekly.CollectionRate != 60 {
		t.Errorf("collectionRate=%f, want 60", weekly.CollectionRate)
	}
	// Last bucket in weekly should correspond to 2026-12-28
	last := weekly.Series[len(weekly.Series)-1]
	if last.Expenses != 600 || last.Income != 400 {
		t.Errorf("last weekly bucket=%+v, want expenses=600 income=400", last)
	}

	monthly := ComputeBillingAnalytics(billings, "invalid-defaults-to-monthly", now)
	if monthly.Range != "monthly" || len(monthly.Series) != 30 {
		t.Errorf("monthly range=%s len=%d", monthly.Range, len(monthly.Series))
	}

	yearly := ComputeBillingAnalytics(billings, "yearly", now)
	if yearly.Range != "yearly" || len(yearly.Series) != 12 {
		t.Errorf("yearly range=%s len=%d", yearly.Range, len(yearly.Series))
	}
	// November should have 500/500, December should have 1000/400
	nov := yearly.Series[10]
	dec := yearly.Series[11]
	if nov.Expenses != 500 || nov.Income != 500 {
		t.Errorf("nov bucket=%+v, want 500/500", nov)
	}
	if dec.Expenses != 1000 || dec.Income != 400 {
		t.Errorf("dec bucket=%+v, want 1000/400", dec)
	}
}

func TestComputeBillingAnalytics_EmptyInput(t *testing.T) {
	now := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	res := ComputeBillingAnalytics(nil, "weekly", now)
	if res.ActiveCycles != 0 || res.CollectionRate != 0 || len(res.Series) != 7 {
		t.Fatalf("unexpected empty analytics: %+v", res)
	}
}
