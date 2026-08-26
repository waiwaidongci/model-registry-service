package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadYAMLAndEnvironmentOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  addr: ':9999'\nlog:\n  level: debug\ngovernance:\n  signature_required: false\n  signature_secret: file-secret\n  model_expiry: 48h\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_FILE", path)
	t.Setenv("SERVER_ADDR", ":9988")
	t.Setenv("MODEL_SIGNATURE_SECRET", "env-secret")
	c := Load()
	if c.Addr != ":9988" || c.LogLevel != "debug" || c.SignatureRequired || c.SignatureSecret != "env-secret" || c.ModelExpiry != 48*time.Hour {
		t.Fatalf("unexpected config: %+v", c)
	}
}
