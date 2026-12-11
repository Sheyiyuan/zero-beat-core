package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirRespectsEnvOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "v1-dev-data")
	t.Setenv(EnvDataDir, custom)

	got, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir() error = %v", err)
	}
	if got != custom {
		t.Fatalf("DataDir() = %q, want %q", got, custom)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatalf("os.Stat(%q) error = %v", got, err)
	}
	if !info.IsDir() {
		t.Fatalf("%q is not a directory", got)
	}
}
