package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/makabas/shared/pkg/discovery"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRoute_Rewrite(t *testing.T) {
	tests := []struct {
		name  string
		route Route
		in    string
		want  string
	}{
		{
			name:  "short path gets APIBase prepended",
			route: Route{Service: "task-mgt-service", Prefix: "/api/task", APIBase: "/api/v1"},
			in:    "/api/task/vehicles/4/tasks",
			want:  "/api/v1/vehicles/4/tasks",
		},
		{
			name:  "already qualified path is preserved",
			route: Route{Service: "task-mgt-service", Prefix: "/api/task", APIBase: "/api/v1"},
			in:    "/api/task/api/v1/vehicles/4/tasks",
			want:  "/api/v1/vehicles/4/tasks",
		},
		{
			name:  "root path uses RootPath when configured",
			route: Route{Service: "appointment-service", Prefix: "/api/appointment", APIBase: "/api/v1/appointment", RootPath: "/api/v1/appointment"},
			in:    "/api/appointment",
			want:  "/api/v1/appointment",
		},
		{
			name:  "trailing slash maps to APIBase when RootPath empty",
			route: Route{Service: "webstore-service", Prefix: "/api/webstore", APIBase: "/api/v1/webstore"},
			in:    "/api/webstore/",
			want:  "/api/v1/webstore",
		},
		{
			name:  "iam login short form maps cleanly",
			route: Route{Service: "iam-service", Prefix: "/api/auth", APIBase: "/api/v1", RootPath: "/api/v1"},
			in:    "/api/auth/login",
			want:  "/api/v1/login",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.route.Rewrite(tc.in); got != tc.want {
				t.Errorf("Rewrite(%q)=%q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHandler_ForwardsRequestUsingFallback(t *testing.T) {
	var seenHost, seenPath, seenQuery string
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seenHost = r.URL.Host
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
		}, nil
	})

	resolver := discovery.NewResolver(nil, map[string]string{
		"webstore-service": "webstore-service:8087",
	})

	e := echo.New()
	e.Any("/api/webstore/*", HandlerWithTransport(resolver, Route{
		Service: "webstore-service",
		Prefix:  "/api/webstore",
		APIBase: "/api/v1/webstore",
	}, transport))

	req := httptest.NewRequest(http.MethodGet, "/api/webstore/products?search=winch", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if seenHost != "webstore-service:8087" || seenPath != "/api/v1/webstore/products" || seenQuery != "search=winch" {
		t.Errorf("upstream saw host=%q path=%q query=%q", seenHost, seenPath, seenQuery)
	}
}

func TestHandler_ServiceUnavailableWhenUnresolved(t *testing.T) {
	resolver := discovery.NewResolver(nil, nil)
	e := echo.New()
	e.Any("/api/missing/*", Handler(resolver, Route{
		Service: "unknown-service",
		Prefix:  "/api/missing",
		APIBase: "/api/v1",
	}))

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/missing/test", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}
