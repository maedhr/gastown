package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/steveyegge/gastown/internal/beads"
	"github.com/steveyegge/gastown/internal/doltserver"
)

func TestEnsureBeadsConfigYAML_CreatesWhenMissing(t *testing.T) {
	beadsDir := t.TempDir()

	if err := beads.EnsureConfigYAML(beadsDir, "hq"); err != nil {
		t.Fatalf("EnsureConfigYAML: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(beadsDir, "config.yaml"))
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}

	got := string(data)
	want := "prefix: hq\nissue-prefix: hq\n"
	if got != want {
		t.Fatalf("config.yaml = %q, want %q", got, want)
	}
}

func TestEnsureBeadsConfigYAML_RepairsPrefixKeysAndPreservesOtherLines(t *testing.T) {
	beadsDir := t.TempDir()
	path := filepath.Join(beadsDir, "config.yaml")
	original := strings.Join([]string{
		"# existing settings",
		"prefix: wrong",
		"sync-branch: main",
		"issue-prefix: wrong",
		"",
	}, "\n")
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}

	if err := beads.EnsureConfigYAML(beadsDir, "hq"); err != nil {
		t.Fatalf("EnsureConfigYAML: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "prefix: hq\n") {
		t.Fatalf("config.yaml missing repaired prefix: %q", text)
	}
	if !strings.Contains(text, "issue-prefix: hq\n") {
		t.Fatalf("config.yaml missing repaired issue-prefix: %q", text)
	}
	if !strings.Contains(text, "sync-branch: main\n") {
		t.Fatalf("config.yaml should preserve unrelated settings: %q", text)
	}
}

func TestEnsureBeadsConfigYAML_AddsMissingIssuePrefixKey(t *testing.T) {
	beadsDir := t.TempDir()
	path := filepath.Join(beadsDir, "config.yaml")
	if err := os.WriteFile(path, []byte("prefix: hq\n"), 0644); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}

	if err := beads.EnsureConfigYAML(beadsDir, "hq"); err != nil {
		t.Fatalf("EnsureConfigYAML: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "prefix: hq\n") {
		t.Fatalf("config.yaml missing prefix: %q", text)
	}
	if !strings.Contains(text, "issue-prefix: hq\n") {
		t.Fatalf("config.yaml missing issue-prefix: %q", text)
	}
}

func TestNormalizeInstallDoltPortEnv_FlagWins(t *testing.T) {
	prev := installDoltPort
	t.Cleanup(func() { installDoltPort = prev })
	installDoltPort = 14001

	t.Setenv("GT_DOLT_PORT", "3307")
	t.Setenv("BEADS_DOLT_PORT", "13754")

	port := normalizeInstallDoltPortEnv(t.TempDir())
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

func TestNormalizeInstallDoltPortEnv_UsesGTWhenSet(t *testing.T) {
	prev := installDoltPort
	t.Cleanup(func() { installDoltPort = prev })
	installDoltPort = 0

	t.Setenv("GT_DOLT_PORT", "13754")
	t.Setenv("BEADS_DOLT_PORT", "3307")

	port := normalizeInstallDoltPortEnv(t.TempDir())
	if port != 13754 {
		t.Fatalf("port = %d, want %d", port, 13754)
	}
	if got := os.Getenv("GT_DOLT_PORT"); got != "13754" {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, "13754")
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != "13754" {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, "13754")
	}
}

func TestNormalizeInstallDoltPortEnv_UsesTownConfigWhenGTUnset(t *testing.T) {
	prev := installDoltPort
	t.Cleanup(func() { installDoltPort = prev })
	installDoltPort = 0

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

	port := normalizeInstallDoltPortEnv(townRoot)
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

func TestNormalizeInstallDoltPortEnv_DefaultIgnoresBeadsInput(t *testing.T) {
	prev := installDoltPort
	t.Cleanup(func() { installDoltPort = prev })
	installDoltPort = 0

	t.Setenv("GT_DOLT_PORT", "")
	t.Setenv("BEADS_DOLT_PORT", "13754")

	port := normalizeInstallDoltPortEnv(t.TempDir())
	if port != doltserver.DefaultPort {
		t.Fatalf("port = %d, want %d", port, doltserver.DefaultPort)
	}
	want := "3307"
	if got := os.Getenv("GT_DOLT_PORT"); got != want {
		t.Fatalf("GT_DOLT_PORT = %q, want %q", got, want)
	}
	if got := os.Getenv("BEADS_DOLT_PORT"); got != want {
		t.Fatalf("BEADS_DOLT_PORT = %q, want %q", got, want)
	}
}
