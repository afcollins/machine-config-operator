package clients

import (
	"testing"

	"k8s.io/client-go/rest"
)

func TestRateLimitedConfig(t *testing.T) {
	base := &rest.Config{
		Host:    "https://localhost:6443",
		QPS:     0,
		Burst:   0,
		APIPath: "/",
	}

	t.Run("sets qps and burst when positive", func(t *testing.T) {
		cfg := rateLimitedConfig(base, "drain-controller", 20, 40)
		if cfg.QPS != 20 {
			t.Errorf("expected QPS 20, got %v", cfg.QPS)
		}
		if cfg.Burst != 40 {
			t.Errorf("expected burst 40, got %v", cfg.Burst)
		}
	})

	t.Run("zero values keep client-go defaults", func(t *testing.T) {
		cfg := rateLimitedConfig(base, "drain-controller", 0, 0)
		if cfg.QPS != 0 {
			t.Errorf("expected QPS to be left unset, got %v", cfg.QPS)
		}
		if cfg.Burst != 0 {
			t.Errorf("expected burst to be left unset, got %v", cfg.Burst)
		}
	})

	t.Run("negative values are ignored", func(t *testing.T) {
		cfg := rateLimitedConfig(base, "drain-controller", -1, -1)
		if cfg.QPS != 0 {
			t.Errorf("expected QPS to be left unset, got %v", cfg.QPS)
		}
		if cfg.Burst != 0 {
			t.Errorf("expected burst to be left unset, got %v", cfg.Burst)
		}
	})

	t.Run("appends user agent without mutating the base config", func(t *testing.T) {
		cfg := rateLimitedConfig(base, "drain-controller", 20, 40)
		if cfg.UserAgent == "" {
			t.Error("expected user agent to be set")
		}
		if base.QPS != 0 || base.Burst != 0 {
			t.Error("expected base config to remain unmodified")
		}
		if base.UserAgent != "" {
			t.Error("expected base config user agent to remain unmodified")
		}
	})
}
