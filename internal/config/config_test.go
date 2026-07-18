package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	path := writeConfig(t, `
listen: ":9000"
rate_limit:
  requests_per_second: 10
  burst: 20
api_keys:
  - k1
routes:
  - prefix: /a/
    upstream: https://a.example.com
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":9000" {
		t.Errorf("listen = %q", cfg.Listen)
	}
	if cfg.RateLimit.RequestsPerSecond != 10 || cfg.RateLimit.Burst != 20 {
		t.Errorf("rate limit not parsed: %+v", cfg.RateLimit)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Prefix != "/a/" {
		t.Errorf("routes not parsed: %+v", cfg.Routes)
	}
}

func TestLoadDefaultsListen(t *testing.T) {
	path := writeConfig(t, `
routes:
  - prefix: /a/
    upstream: https://a.example.com
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":8080" {
		t.Errorf("expected default listen :8080, got %q", cfg.Listen)
	}
}

func TestLoadRejectsNoRoutes(t *testing.T) {
	path := writeConfig(t, `listen: ":8080"`)
	if _, err := Load(path); err == nil {
		t.Error("expected error when no routes are defined")
	}
}

func TestLoadRejectsIncompleteRoute(t *testing.T) {
	path := writeConfig(t, `
routes:
  - prefix: /a/
`)
	if _, err := Load(path); err == nil {
		t.Error("expected error when a route is missing its upstream")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("does-not-exist.yaml"); err == nil {
		t.Error("expected error for missing file")
	}
}
