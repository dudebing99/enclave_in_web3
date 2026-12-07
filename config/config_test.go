package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func loadTestYAML(t *testing.T, yamlContent string) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(strings.NewReader(yamlContent)); err != nil {
		t.Fatalf("read test YAML: %v", err)
	}
}

func TestGetRateLimitConfigDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cfg := GetRateLimitConfig()
	if !cfg.Enabled {
		t.Fatal("expected rate limit to be enabled by default")
	}
	if cfg.RequestsPerSecond != DefaultRateLimitRequests {
		t.Fatalf("RequestsPerSecond = %d, want %d", cfg.RequestsPerSecond, DefaultRateLimitRequests)
	}
	if cfg.Burst != DefaultRateLimitRequests {
		t.Fatalf("Burst = %d, want %d", cfg.Burst, DefaultRateLimitRequests)
	}
}

func TestGetRateLimitConfigYAML(t *testing.T) {
	loadTestYAML(t, `
gateway:
  enable-rate-limit: true
  rate-limit-per-second: 500
`)
	cfg := GetRateLimitConfig()
	if !cfg.Enabled || cfg.RequestsPerSecond != 500 || cfg.Burst != 500 {
		t.Fatalf("got %+v, want Enabled=true RequestsPerSecond=500 Burst=500", cfg)
	}

	loadTestYAML(t, `
gateway:
  enable-rate-limit: false
  rate-limit-per-second: 0
  rate-limit-burst: 250
`)
	cfg = GetRateLimitConfig()
	if cfg.Enabled {
		t.Fatal("expected Enabled=false from YAML")
	}
	if cfg.RequestsPerSecond != DefaultRateLimitRequests {
		t.Fatalf("non-positive rate should fall back to %d, got %d", DefaultRateLimitRequests, cfg.RequestsPerSecond)
	}
	if cfg.Burst != 250 {
		t.Fatalf("Burst = %d, want 250", cfg.Burst)
	}
}

func TestGetRateLimitConfigEnvOverrides(t *testing.T) {
	loadTestYAML(t, `
gateway:
  enable-rate-limit: true
  rate-limit-per-second: 1000
  rate-limit-burst: 1000
`)
	t.Setenv(EnvRateLimitEnabled, "false")
	t.Setenv(EnvRateLimitPerSecond, "250")
	t.Setenv(EnvRateLimitBurst, "50")

	cfg := GetRateLimitConfig()
	if cfg.Enabled {
		t.Fatal("expected ENCLAVE_RATE_LIMIT_ENABLED=false to override YAML")
	}
	if cfg.RequestsPerSecond != 250 {
		t.Fatalf("RequestsPerSecond = %d, want 250", cfg.RequestsPerSecond)
	}
	if cfg.Burst != 50 {
		t.Fatalf("Burst = %d, want 50", cfg.Burst)
	}

	// Invalid environment values should fall back to YAML values.
	t.Setenv(EnvRateLimitEnabled, "not-a-bool")
	t.Setenv(EnvRateLimitPerSecond, "-10")
	t.Setenv(EnvRateLimitBurst, "abc")
	cfg = GetRateLimitConfig()
	if !cfg.Enabled || cfg.RequestsPerSecond != 1000 || cfg.Burst != 1000 {
		t.Fatalf("invalid env values should fall back to YAML, got %+v", cfg)
	}
}
