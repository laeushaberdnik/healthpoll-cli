package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "endpoints.ini")
	content := `# local checks
[api]
url = http://127.0.0.1:8080/health
timeout = 2s

[worker]
url = http://127.0.0.1:9090/healthz
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 2 {
		t.Fatalf("got %d endpoints, want 2", len(cfg.Endpoints))
	}
	if cfg.Endpoints[0].Name != "api" || cfg.Endpoints[0].Timeout != 2*time.Second {
		t.Fatalf("unexpected first endpoint: %+v", cfg.Endpoints[0])
	}
	if cfg.Endpoints[1].Timeout != 3*time.Second {
		t.Fatalf("default timeout = %v, want 3s", cfg.Endpoints[1].Timeout)
	}
}

func TestLoadConfigRejectsMissingURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.ini")
	if err := os.WriteFile(path, []byte("[api]\ntimeout = 1s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected an error for a section without a url")
	}
}

func TestLoadConfigRejectsNoEndpoints(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.ini")
	if err := os.WriteFile(path, []byte("# no sections\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected an error for an empty config")
	}
}

func TestPollAllAndRender(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	cfg := Config{Endpoints: []Endpoint{
		{Name: "good", URL: server.URL + "/good", Timeout: time.Second},
		{Name: "bad", URL: server.URL + "/bad", Timeout: time.Second},
	}}
	p := NewPoller(server.Client())
	results := p.PollAll(context.Background(), cfg)
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if !results[0].Healthy() {
		t.Fatalf("first result should be healthy: %+v", results[0])
	}
	if results[1].Healthy() {
		t.Fatalf("second result should be unhealthy: %+v", results[1])
	}

	var out strings.Builder
	RenderTable(&out, results)
	text := out.String()
	for _, want := range []string{"NAME", "good", "OK", "503", "1/2 healthy"} {
		if !strings.Contains(text, want) {
			t.Fatalf("rendered table missing %q:\n%s", want, text)
		}
	}
}
