package config

import "testing"

func TestConfigValidate(t *testing.T) {
	t.Run("missing secrets produce warnings", func(t *testing.T) {
		cfg := &Config{Mode: "release"}
		warnings := cfg.Validate()
		if len(warnings) != 2 {
			t.Fatalf("expected 2 warnings, got %d: %v", len(warnings), warnings)
		}
	})

	t.Run("default jwt secret in release mode produces warning", func(t *testing.T) {
		cfg := &Config{
			Mode:   "release",
			JWT:    JWT{Secret: "vital_fitness_secret_key"},
			WeChat: WeChat{AppID: "wx123", AppSecret: "secret123"},
		}
		warnings := cfg.Validate()
		if len(warnings) != 1 {
			t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
		}
	})

	t.Run("proper release config produces no warnings", func(t *testing.T) {
		cfg := &Config{
			Mode:   "release",
			JWT:    JWT{Secret: "super-strong-random-jwt-secret-key"},
			WeChat: WeChat{AppID: "wx123", AppSecret: "secret123"},
		}
		warnings := cfg.Validate()
		if len(warnings) != 0 {
			t.Fatalf("expected 0 warnings, got %v", warnings)
		}
	})
}
