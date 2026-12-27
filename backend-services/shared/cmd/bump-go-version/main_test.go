package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateGoVersion(t *testing.T) {
	tmp := t.TempDir()

	files := map[string]string{
		"compose.yaml":                      "args:\n  - GO_VERSION=1.25-alpine\n",
		"backend-services/svc/go.mod":       "module example.com/svc\n\ngo 1.25.1\n",
		"backend-services/svc/Dockerfile":   "FROM golang:1.25-alpine AS builder\n",
		"frontend/go.mod":                   "go 1.20\n",
	}

	for rel, content := range files {
		full := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	updated, err := updateGoVersion(tmp, "1.26.1")
	if err != nil {
		t.Fatalf("updateGoVersion failed: %v", err)
	}
	if len(updated) != 3 {
		t.Fatalf("expected 3 updated files, got %v", updated)
	}

	composeRaw, _ := os.ReadFile(filepath.Join(tmp, "compose.yaml"))
	if !strings.Contains(string(composeRaw), "GO_VERSION=1.26.1-alpine") {
		t.Errorf("compose not updated: %s", composeRaw)
	}
	modRaw, _ := os.ReadFile(filepath.Join(tmp, "backend-services/svc/go.mod"))
	if !strings.Contains(string(modRaw), "go 1.26.1") {
		t.Errorf("go.mod not updated: %s", modRaw)
	}
	dockerRaw, _ := os.ReadFile(filepath.Join(tmp, "backend-services/svc/Dockerfile"))
	if !strings.Contains(string(dockerRaw), "golang:1.26.1-alpine") {
		t.Errorf("Dockerfile not updated: %s", dockerRaw)
	}
	frontendRaw, _ := os.ReadFile(filepath.Join(tmp, "frontend/go.mod"))
	if strings.Contains(string(frontendRaw), "1.26.1") {
		t.Errorf("frontend directory should have been skipped")
	}
}
