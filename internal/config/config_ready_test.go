package config

import (
	"os"
	"testing"
)

func TestLoadReadyEnvDoesNotPanic(t *testing.T) {
	os.Setenv("READY", "true")
	defer os.Unsetenv("READY")
	c := Load()
	if !c.Ready {
		t.Fatal("READY env did not set Ready")
	}
}

func TestLoadLogLevelEnvDoesNotPanic(t *testing.T) {
	os.Setenv("LOG_LEVEL", "debug")
	defer os.Unsetenv("LOG_LEVEL")
	c := Load()
	if c.LogLevel != "debug" {
		t.Fatalf("LOG_LEVEL env did not set LogLevel: %q", c.LogLevel)
	}
}
