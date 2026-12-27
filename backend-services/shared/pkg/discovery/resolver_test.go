package discovery

import (
	"errors"
	"testing"
	"time"

	"github.com/hashicorp/consul/api"
)

type fakeRegistry struct {
	entries map[string][]*api.ServiceEntry
	err     error
	calls   int
}

func (f *fakeRegistry) Register(RegistryConfig) error { return nil }
func (f *fakeRegistry) Deregister() error             { return nil }
func (f *fakeRegistry) ResolveService(name string) ([]*api.ServiceEntry, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.entries[name], nil
}

func TestResolver_ConsulCacheAndFallback(t *testing.T) {
	reg := &fakeRegistry{
		entries: map[string][]*api.ServiceEntry{
			"billing-service": {
				{
					Service: &api.AgentService{
						Address: "10.0.0.5",
						Port:    8083,
						Meta:    map[string]string{"rest_port": "8089", "bad": "abc"},
					},
				},
			},
		},
	}

	r := NewResolver(reg, map[string]string{
		"iam-service": "iam-service:8084",
	})
	r.SetTTL(50 * time.Millisecond)

	// 1. Resolves from Consul and caches
	target, err := r.Resolve("billing-service")
	if err != nil {
		t.Fatalf("Resolve billing-service: %v", err)
	}
	if target.HostPort() != "10.0.0.5:8083" || target.URL("http") != "http://10.0.0.5:8083" {
		t.Errorf("unexpected target: %+v", target)
	}
	if p, ok := target.MetaPort("rest_port"); !ok || p != 8089 {
		t.Errorf("MetaPort rest_port=%d,%v", p, ok)
	}
	if _, ok := target.MetaPort("bad"); ok {
		t.Errorf("expected invalid MetaPort to return false")
	}

	// Second call hits cache (no extra Consul call)
	_, _ = r.Resolve("billing-service")
	if reg.calls != 1 {
		t.Errorf("expected 1 registry call due to cache, got %d", reg.calls)
	}

	// Invalidate forces re-query
	r.Invalidate("billing-service")
	_, _ = r.Resolve("billing-service")
	if reg.calls != 2 {
		t.Errorf("expected 2 registry calls after invalidate, got %d", reg.calls)
	}

	// 2. Falls back when Consul returns empty / error
	reg.err = errors.New("consul unreachable")
	iamTarget, err := r.Resolve("iam-service")
	if err != nil || iamTarget.HostPort() != "iam-service:8084" {
		t.Fatalf("fallback iam-service failed: %+v, %v", iamTarget, err)
	}

	// 3. Unknown service without fallback errors
	if _, err := r.Resolve("ghost-service"); err == nil {
		t.Error("expected error for unknown service")
	}
}
