package invoice

import (
	"strings"
	"testing"
	"time"

	"github.com/makabas/billing-service/internal/models"
)

func TestRenderer_LetterheadAndInvoice(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

	lh, err := r.RenderLetterhead(now)
	if err != nil {
		t.Fatalf("RenderLetterhead failed: %v", err)
	}
	for _, want := range []string{"MAKABASLA", "28 December 2026", "Official Correspondence", "window.print()"} {
		if !strings.Contains(lh, want) {
			t.Errorf("letterhead missing %q", want)
		}
	}

	billing := &models.Billing{
		ID:            "bill-42",
		VehicleID:     42,
		TotalExpenses: 125000.50,
		TotalAdvances: 50000,
		BalanceDue:    75000.50,
		Expenses: []models.Expense{
			{ID: "e1", Date: "2026-12-20", Description: "Heavy Duty <Bumper>", Amount: 125000.50},
		},
		Advances: []models.Advance{
			{ID: "a1", Date: "2026-12-21", Description: "Bank Transfer", Amount: 50000},
		},
	}

	inv, err := r.RenderInvoice(billing, "WP CAB-1234", now)
	if err != nil {
		t.Fatalf("RenderInvoice failed: %v", err)
	}
	for _, want := range []string{
		"WP CAB-1234",
		"INV-V42",
		"Heavy Duty &lt;Bumper&gt;",
		"LKR 125,000.50",
		"LKR 50,000.00",
		"LKR 75,000.50",
	} {
		if !strings.Contains(inv, want) {
			t.Errorf("invoice missing %q", want)
		}
	}

	if _, err := r.RenderInvoice(nil, "", now); err == nil {
		t.Error("expected error for nil billing")
	}
}

func TestFormatCurrency(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "LKR 0.00"},
		{99.5, "LKR 99.50"},
		{1234567.89, "LKR 1,234,567.89"},
		{-2500, "-LKR 2,500.00"},
	}
	for _, tc := range cases {
		if got := formatCurrency(tc.in); got != tc.want {
			t.Errorf("formatCurrency(%v)=%q, want %q", tc.in, got, tc.want)
		}
	}
}
