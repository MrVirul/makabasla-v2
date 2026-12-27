package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestInternalClient_TokenPropagationAndRetry(t *testing.T) {
	var attempts atomic.Int32
	var receivedAuth string

	ic := NewInternalClient()
	ic.GetClient().SetRetryWaitTime(5 * time.Millisecond)
	ic.GetClient().SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		receivedAuth = r.Header.Get(echo.HeaderAuthorization)
		if attempts.Add(1) == 1 {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("temporary failure")),
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"status":"ok"}`)),
		}, nil
	}))

	ctx := context.WithValue(context.Background(), AuthContextKey, "Bearer test-jwt")
	resp, err := ic.GetClient().R().SetContext(ctx).Get("http://internal-service.local/check")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		t.Fatalf("status=%d, want 200", resp.StatusCode())
	}
	if attempts.Load() != 2 {
		t.Errorf("expected 2 attempts (1 retry), got %d", attempts.Load())
	}
	if receivedAuth != "Bearer test-jwt" {
		t.Errorf("expected propagated auth header, got %q", receivedAuth)
	}
}

func TestExtractTokenMiddleware(t *testing.T) {
	e := echo.New()
	e.Use(ExtractTokenMiddleware())

	var extracted string
	e.GET("/check", func(c echo.Context) error {
		if v, ok := RequestContext(c).Value(AuthContextKey).(string); ok {
			extracted = v
		}
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	req.Header.Set(echo.HeaderAuthorization, "Bearer abc-123")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || extracted != "Bearer abc-123" {
		t.Fatalf("status=%d extracted=%q", rec.Code, extracted)
	}
}
