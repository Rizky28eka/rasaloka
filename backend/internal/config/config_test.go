package config

import "testing"

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	if got := FromEnv().HTTPAddr; got != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", got)
	}
}

func TestFromEnvOverride(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9000")
	if got := FromEnv().HTTPAddr; got != ":9000" {
		t.Fatalf("HTTPAddr = %q, want :9000", got)
	}
}
