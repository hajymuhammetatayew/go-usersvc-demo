package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	t.Run("uses environment value", func(t *testing.T) {
		t.Setenv("CONFIG_GET_ENV_VALUE_TEST", "configured")
		if got := getEnv("CONFIG_GET_ENV_VALUE_TEST", "fallback"); got != "configured" {
			t.Fatalf("getEnv() = %q, want %q", got, "configured")
		}
	})

	t.Run("uses fallback for empty value", func(t *testing.T) {
		t.Setenv("CONFIG_GET_ENV_EMPTY_TEST", "")
		if got := getEnv("CONFIG_GET_ENV_EMPTY_TEST", "fallback"); got != "fallback" {
			t.Fatalf("getEnv() = %q, want %q", got, "fallback")
		}
	})

	t.Run("uses fallback for missing variable", func(t *testing.T) {
		const key = "CONFIG_GET_ENV_MISSING_TEST"
		original, hadOriginal := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if hadOriginal {
				if err := os.Setenv(key, original); err != nil {
					t.Errorf("restore environment variable: %v", err)
				}
				return
			}
			if err := os.Unsetenv(key); err != nil {
				t.Errorf("unset environment variable: %v", err)
			}
		})

		if got := getEnv(key, "fallback"); got != "fallback" {
			t.Fatalf("getEnv() = %q, want %q", got, "fallback")
		}
	})
}
