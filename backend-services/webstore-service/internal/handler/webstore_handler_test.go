package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/webstore-service/internal/models"
)

type stubWebstoreService struct {
	products []models.Product
	nextID   uint
	buyErr   error
}

func (s *stubWebstoreService) GetAllProducts() ([]models.Product, error) {
	return s.products, nil
}
func (s *stubWebstoreService) SearchProducts(query string) ([]models.Product, error) {
	var out []models.Product
	q := strings.ToLower(query)
	for _, p := range s.products {
		if strings.Contains(strings.ToLower(p.Name), q) {
			out = append(out, p)
		}
	}
	return out, nil
}
func (s *stubWebstoreService) CreateProduct(p *models.Product) error {
	s.nextID++
	p.ID = s.nextID
	s.products = append(s.products, *p)
	return nil
}
func (s *stubWebstoreService) UpdateProduct(p *models.Product) error {
	for i := range s.products {
		if s.products[i].ID == p.ID {
			s.products[i] = *p
			return nil
		}
	}
	return errors.New("not found")
}
func (s *stubWebstoreService) DeleteProduct(id uint) error {
	for i := range s.products {
		if s.products[i].ID == id {
			s.products = append(s.products[:i], s.products[i+1:]...)
			return nil
		}
	}
	return nil
}
func (s *stubWebstoreService) BuyProduct(id uint, quantity int) error {
	return s.buyErr
}
func (s *stubWebstoreService) GetAnalytics() (map[string]interface{}, error) {
	return map[string]interface{}{
		"totalRevenue":   45000.0,
		"totalItemsSold": 12,
		"activeProducts": len(s.products),
		"lowStockItems":  1,
	}, nil
}

func TestWebstoreHandler_Endpoints(t *testing.T) {
	svc := &stubWebstoreService{}
	e := echo.New()
	NewWebstoreHandler(svc).RegisterRoutes(e)

	// Health
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health=%d", rec.Code)
	}

	// Create product
	req := httptest.NewRequest(http.MethodPost, "/api/v1/webstore/products", bytes.NewBufferString(`{"name":"LED Light Bar","category":"Lighting","price":18500,"stock":10}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create=%d", rec.Code)
	}

	// List & Search
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/webstore/products?search=light", nil))
	var found []models.Product
	_ = json.Unmarshal(rec.Body.Bytes(), &found)
	if rec.Code != http.StatusOK || len(found) != 1 {
		t.Errorf("search=%d len=%d", rec.Code, len(found))
	}

	// Update product
	req = httptest.NewRequest(http.MethodPut, "/api/v1/webstore/products/1", bytes.NewBufferString(`{"name":"LED Light Bar Pro","category":"Lighting","price":21000,"stock":8}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("update=%d", rec.Code)
	}

	// Buy success & insufficient stock
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/webstore/products/1/buy", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("buy ok=%d", rec.Code)
	}

	svc.buyErr = errors.New("insufficient stock")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/webstore/products/1/buy", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("buy insufficient=%d, want 400", rec.Code)
	}

	// Analytics
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/webstore/analytics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "totalRevenue") {
		t.Errorf("analytics=%d %s", rec.Code, rec.Body.String())
	}

	// Delete product & invalid id
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/webstore/products/1", nil))
	if rec.Code != http.StatusNoContent {
		t.Errorf("delete=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/webstore/products/bad", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("delete bad id=%d, want 400", rec.Code)
	}
}
