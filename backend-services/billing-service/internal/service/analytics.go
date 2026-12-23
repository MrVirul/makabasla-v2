package service

import (
	"strings"
	"time"

	"github.com/makabas/billing-service/internal/models"
)

// TimeSeriesPoint represents a single bucket of cashflow (advances vs expenses).
type TimeSeriesPoint struct {
	Name     string  `json:"name"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
}

// BillingAnalytics summarizes financial performance across all active billings.
type BillingAnalytics struct {
	Range             string            `json:"range"`
	TotalRevenue      float64           `json:"total_revenue"`
	TotalAdvances     float64           `json:"total_advances"`
	TotalBalance      float64           `json:"total_balance"`
	ActiveCycles      int               `json:"active_cycles"`
	SettledCycles     int               `json:"settled_cycles"`
	CollectionRate    float64           `json:"collection_rate"`
	BillingVehicleIDs []uint            `json:"billing_vehicle_ids"`
	Series            []TimeSeriesPoint `json:"series"`
	Billings          []models.Billing  `json:"billings"`
}

// ComputeBillingAnalytics computes KPI totals and time-series cashflow buckets
// for the requested window ("weekly", "monthly", or "yearly") relative to now.
func ComputeBillingAnalytics(billings []models.Billing, timeRange string, now time.Time) BillingAnalytics {
	normalized := normalizeTimeRange(timeRange)
	now = now.UTC()

	var totalRevenue, totalAdvances, totalBalance float64
	settled := 0
	vehicleIDs := make([]uint, 0, len(billings))

	for _, b := range billings {
		totalRevenue += b.TotalExpenses
		totalAdvances += b.TotalAdvances
		totalBalance += b.BalanceDue
		vehicleIDs = append(vehicleIDs, b.VehicleID)
		if b.BalanceDue <= 0 {
			settled++
		}
	}

	collectionRate := 0.0
	if totalRevenue > 0 {
		collectionRate = (totalAdvances / totalRevenue) * 100.0
	}

	series := buildTimeSeries(billings, normalized, now)

	return BillingAnalytics{
		Range:             normalized,
		TotalRevenue:      totalRevenue,
		TotalAdvances:     totalAdvances,
		TotalBalance:      totalBalance,
		ActiveCycles:      len(billings),
		SettledCycles:     settled,
		CollectionRate:    collectionRate,
		BillingVehicleIDs: vehicleIDs,
		Series:            series,
		Billings:          billings,
	}
}

func normalizeTimeRange(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "weekly":
		return "weekly"
	case "yearly":
		return "yearly"
	default:
		return "monthly"
	}
}

func buildTimeSeries(billings []models.Billing, timeRange string, now time.Time) []TimeSeriesPoint {
	type bucket struct {
		key   string
		point TimeSeriesPoint
	}

	var buckets []bucket
	var startDate time.Time
	var keyForDate func(time.Time) string

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	switch timeRange {
	case "weekly":
		startDate = today.AddDate(0, 0, -6)
		keyForDate = func(t time.Time) string { return t.Format("2006-01-02") }
		for i := 6; i >= 0; i-- {
			d := today.AddDate(0, 0, -i)
			buckets = append(buckets, bucket{
				key:   keyForDate(d),
				point: TimeSeriesPoint{Name: d.Format("Mon")},
			})
		}
	case "yearly":
		firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		startDate = firstOfMonth.AddDate(0, -11, 0)
		keyForDate = func(t time.Time) string { return t.Format("2006-01") }
		for i := 11; i >= 0; i-- {
			d := firstOfMonth.AddDate(0, -i, 0)
			buckets = append(buckets, bucket{
				key:   keyForDate(d),
				point: TimeSeriesPoint{Name: d.Format("Jan")},
			})
		}
	default: // monthly (30-day rolling window)
		startDate = today.AddDate(0, 0, -29)
		keyForDate = func(t time.Time) string { return t.Format("2006-01-02") }
		for i := 29; i >= 0; i-- {
			d := today.AddDate(0, 0, -i)
			buckets = append(buckets, bucket{
				key:   keyForDate(d),
				point: TimeSeriesPoint{Name: d.Format("02 Jan")},
			})
		}
	}

	indexByKey := make(map[string]int, len(buckets))
	for i, b := range buckets {
		indexByKey[b.key] = i
	}

	for _, b := range billings {
		for _, exp := range b.Expenses {
			t, ok := parseLedgerDate(exp.Date)
			if !ok || t.Before(startDate) {
				continue
			}
			if idx, exists := indexByKey[keyForDate(t)]; exists {
				buckets[idx].point.Expenses += exp.Amount
			}
		}
		for _, adv := range b.Advances {
			t, ok := parseLedgerDate(adv.Date)
			if !ok || t.Before(startDate) {
				continue
			}
			if idx, exists := indexByKey[keyForDate(t)]; exists {
				buckets[idx].point.Income += adv.Amount
			}
		}
	}

	out := make([]TimeSeriesPoint, len(buckets))
	for i, b := range buckets {
		out[i] = b.point
	}
	return out
}

func parseLedgerDate(raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, false
	}
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"2006-01-02 15:04:05",
		"02 Jan 2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
