package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func signTestToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return s
}

func TestJwtAuthMiddleware(t *testing.T) {
	const secret = "test-gateway-secret"

	e := echo.New()
	e.Use(JwtAuthMiddleware(secret))
	e.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	e.POST("/api/auth/login", func(c echo.Context) error {
		return c.String(http.StatusOK, "login")
	})
	e.GET("/api/protected", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"user_id": c.Request().Header.Get("X-User-Id"),
			"email":   c.Request().Header.Get("X-User-Email"),
		})
	})

	// Skipped routes
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/health"},
		{http.MethodPost, "/api/auth/login"},
	} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("skipped route %s %s got %d", tc.method, tc.path, rec.Code)
		}
	}

	// Missing Authorization header
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/protected", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("missing auth: got %d, want 401", rec.Code)
	}

	// Wrong secret
	badTok := signTestToken(t, "wrong-secret", jwt.MapClaims{"sub": "u1"})
	req := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("Authorization", "Bearer "+badTok)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("bad signature: got %d, want 401", rec.Code)
	}

	// Expired token
	expiredTok := signTestToken(t, secret, jwt.MapClaims{
		"sub": "u1",
		"exp": time.Now().Add(-time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("Authorization", "Bearer "+expiredTok)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expired token: got %d, want 401", rec.Code)
	}

	// Valid token populates X-User-Id and X-User-Email
	validTok := signTestToken(t, secret, jwt.MapClaims{
		"sub":   "user-123",
		"email": "driver@makabasla.com",
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("Authorization", "Bearer "+validTok)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid token: got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "user-123") || !strings.Contains(rec.Body.String(), "driver@makabasla.com") {
		t.Errorf("missing propagated headers in response: %s", rec.Body.String())
	}
}

func TestRequestIDSecurityAndLoggingMiddleware(t *testing.T) {
	var logged string
	e := echo.New()
	e.Use(RequestIDMiddleware())
	e.Use(SecurityHeadersMiddleware())
	e.Use(RequestLoggerMiddleware(func(format string, args ...any) {
		logged = fmt.Sprintf(format, args...)
	}))
	e.GET("/ping", func(c echo.Context) error {
		return c.String(http.StatusOK, "pong")
	})

	// Auto-generated request ID
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	reqID := rec.Header().Get(HeaderRequestID)
	if reqID == "" {
		t.Fatal("expected generated X-Request-ID header")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing nosniff header")
	}
	if !strings.Contains(logged, "method=GET") || !strings.Contains(logged, reqID) {
		t.Errorf("unexpected log line: %q", logged)
	}

	// Preserves caller-provided X-Request-ID
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(HeaderRequestID, "trace-abc-99")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Header().Get(HeaderRequestID) != "trace-abc-99" {
		t.Errorf("expected preserved trace id, got %q", rec.Header().Get(HeaderRequestID))
	}
}
