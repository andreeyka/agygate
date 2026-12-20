package orca

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLinuxRuntimeDiscovery(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux paths")
	}
	home := t.TempDir()
	config := filepath.Join(home, "config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("ORCA_USER_DATA_PATH", "")
	write := func(dir, endpoint string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "orca-runtime.json"), []byte(`{"authToken":"test","transports":[{"kind":"unix","endpoint":"`+endpoint+`"}]}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		r, err := Connect()
		if err != nil {
			t.Fatal(err)
		}
		if r.endpoint != want {
			t.Fatalf("got %q, want %q", r.endpoint, want)
		}
	}
	write(filepath.Join(home, ".orca"), "server")
	check("server")
	write(filepath.Join(config, "orca"), "desktop")
	check("desktop")
	override := filepath.Join(home, "override")
	t.Setenv("ORCA_USER_DATA_PATH", override)
	if _, err := Connect(); err == nil {
		t.Fatal("missing explicit path must not fall back")
	}
	write(override, "explicit")
	check("explicit")
}
