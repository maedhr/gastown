package doltserver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizePortEnv_ExplicitWins(t *testing.T) {
	t.Setenv("GT_DOLT_PORT", "3307")
	t.Setenv("BEADS_DOLT_PORT", "13754")

	port := NormalizePortEnv("", 14001)
	if port != 14001 {
		t.Fatalf("port = %d, want %d", port, 14001)
	}
	if got := os.Getenv("GT_DOLT_PORT"); got != "14001" {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, "14001")
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != "14001" {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, "14001")
	}
}

func TestNormalizePortEnv_GTWinsOverTownConfig(t *testing.T) {
	townRoot := t.TempDir()
	mayorDir := filepath.Join(townRoot, "mayor")
	if err := os.MkdirAll(mayorDir, 0755); err != nil {
		t.Fatalf("mkdir mayor: %v", err)
	}
	daemonJSON := `{"type":"daemon-patrol-config","version":1,"env":{"GT_DOLT_PORT":"13902"}}`
	if err := os.WriteFile(filepath.Join(mayorDir, "daemon.json"), []byte(daemonJSON), 0644); err != nil {
		t.Fatalf("write daemon.json: %v", err)
	}

	t.Setenv("GT_DOLT_PORT", "14001")
	t.Setenv("BEADS_DOLT_PORT", "3307")

	port := NormalizePortEnv(townRoot, 0)
	if port != 14001 {
		t.Fatalf("port = %d, want %d", port, 14001)
	}
	if got := os.Getenv("GT_DOLT_PORT"); got != "14001" {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, "14001")
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != "14001" {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, "14001")
	}
}

func TestNormalizePortEnv_UsesTownConfigWhenGTUnset(t *testing.T) {
	townRoot := t.TempDir()
	mayorDir := filepath.Join(townRoot, "mayor")
	if err := os.MkdirAll(mayorDir, 0755); err != nil {
		t.Fatalf("mkdir mayor: %v", err)
	}
	daemonJSON := `{"type":"daemon-patrol-config","version":1,"env":{"GT_DOLT_PORT":"13902"}}`
	if err := os.WriteFile(filepath.Join(mayorDir, "daemon.json"), []byte(daemonJSON), 0644); err != nil {
		t.Fatalf("write daemon.json: %v", err)
	}

	t.Setenv("GT_DOLT_PORT", "")
	t.Setenv("BEADS_DOLT_PORT", "3307")

	port := NormalizePortEnv(townRoot, 0)
	if port != 13902 {
		t.Fatalf("port = %d, want %d", port, 13902)
	}
	if got := os.Getenv("GT_DOLT_PORT"); got != "13902" {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, "13902")
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != "13902" {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, "13902")
	}
}

func TestNormalizePortEnv_IgnoresBeadsAsInput(t *testing.T) {
	t.Setenv("GT_DOLT_PORT", "")
	t.Setenv("BEADS_DOLT_PORT", "13902")

	port := NormalizePortEnv("", 0)
	if port != DefaultPort {
		t.Fatalf("port = %d, want %d", port, DefaultPort)
	}
	want := "3307"
	if got := os.Getenv("GT_DOLT_PORT"); got != want {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, want)
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != want {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, want)
	}
}
