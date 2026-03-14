package witness

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/steveyegge/gastown/internal/beads"
	"github.com/steveyegge/gastown/internal/config"
)

func TestBuildWitnessStartCommand_UsesRoleConfig(t *testing.T) {
	t.Parallel()
	roleCfg := &beads.RoleConfig{
		StartCommand: "exec run --town {town} --rig {rig} --role {role}",
	}

	got, err := buildWitnessStartCommand("/town/rig", "gastown", "/town", "", "", roleCfg)
	if err != nil {
		t.Fatalf("buildWitnessStartCommand: %v", err)
	}

	want := "exec env -u CLAUDECODE NODE_OPTIONS='' run --town /town --rig gastown --role witness"
	if got != want {
		t.Errorf("buildWitnessStartCommand = %q, want %q", got, want)
	}
}

func TestBuildWitnessStartCommand_DefaultsToRuntime(t *testing.T) {
	t.Parallel()
	got, err := buildWitnessStartCommand("/town/rig", "gastown", "/town", "", "", nil)
	if err != nil {
		t.Fatalf("buildWitnessStartCommand: %v", err)
	}

	if !strings.Contains(got, "GT_ROLE=gastown/witness") {
		t.Errorf("expected GT_ROLE=gastown/witness in command, got %q", got)
	}
	if !strings.Contains(got, "BD_ACTOR=gastown/witness") {
		t.Errorf("expected BD_ACTOR=gastown/witness in command, got %q", got)
	}
}

// TestRoleConfigEnvVars_ExpandsQualifiedGTRole verifies that the TOML env vars
// expand GT_ROLE to a qualified value (e.g., "gastown/witness" not "witness").
func TestRoleConfigEnvVars_ExpandsQualifiedGTRole(t *testing.T) {
	t.Parallel()
	roleCfg := &beads.RoleConfig{
		EnvVars: map[string]string{
			"GT_ROLE":  "{rig}/witness",
			"GT_SCOPE": "rig",
		},
	}

	got := roleConfigEnvVars(roleCfg, "/town", "gastown")
	if got["GT_ROLE"] != "gastown/witness" {
		t.Errorf("GT_ROLE = %q, want %q", got["GT_ROLE"], "gastown/witness")
	}
	if got["GT_SCOPE"] != "rig" {
		t.Errorf("GT_SCOPE = %q, want %q", got["GT_SCOPE"], "rig")
	}
}

// TestRoleConfigEnvVars_NilConfig verifies nil roleConfig returns nil.
func TestRoleConfigEnvVars_NilConfig(t *testing.T) {
	t.Parallel()
	got := roleConfigEnvVars(nil, "/town", "gastown")
	if got != nil {
		t.Errorf("expected nil for nil roleConfig, got %v", got)
	}
}

func TestBuildWitnessStartCommand_AgentOverrideWins(t *testing.T) {
	t.Parallel()
	roleCfg := &beads.RoleConfig{
		StartCommand: "exec run --role {role}",
	}

	got, err := buildWitnessStartCommand("/town/rig", "gastown", "/town", "", "codex", roleCfg)
	if err != nil {
		t.Fatalf("buildWitnessStartCommand: %v", err)
	}
	if strings.Contains(got, "exec run") {
		t.Fatalf("expected agent override to bypass role start_command, got %q", got)
	}
	if !strings.Contains(got, "GT_ROLE=gastown/witness") {
		t.Errorf("expected GT_ROLE=gastown/witness in command, got %q", got)
	}
}

func TestBuildWitnessStartCommand_UsesResolvedTownDefaultAgent(t *testing.T) {
	townRoot := t.TempDir()
	writeAgentStub(t, townRoot, "codex")

	settings := config.NewTownSettings()
	settings.DefaultAgent = "codex"
	if err := config.SaveTownSettings(config.TownSettingsPath(townRoot), settings); err != nil {
		t.Fatalf("SaveTownSettings: %v", err)
	}

	got, err := buildWitnessStartCommand(filepath.Join(townRoot, "gastown"), "gastown", townRoot, "", "", nil)
	if err != nil {
		t.Fatalf("buildWitnessStartCommand: %v", err)
	}

	if !strings.Contains(got, "codex") {
		t.Fatalf("expected resolved codex command, got %q", got)
	}
	if strings.Contains(got, "claude --dangerously-skip-permissions") {
		t.Fatalf("did not expect hardcoded claude command, got %q", got)
	}
}

func TestBuildWitnessStartCommand_ExplicitOverrideStillWinsWithNonClaudeDefault(t *testing.T) {
	townRoot := t.TempDir()
	writeAgentStub(t, townRoot, "codex")

	settings := config.NewTownSettings()
	settings.DefaultAgent = "codex"
	if err := config.SaveTownSettings(config.TownSettingsPath(townRoot), settings); err != nil {
		t.Fatalf("SaveTownSettings: %v", err)
	}

	roleCfg := &beads.RoleConfig{
		StartCommand: "exec echo explicit-witness-override",
	}
	got, err := buildWitnessStartCommand(filepath.Join(townRoot, "gastown"), "gastown", townRoot, "", "", roleCfg)
	if err != nil {
		t.Fatalf("buildWitnessStartCommand: %v", err)
	}

	want := "exec env -u CLAUDECODE NODE_OPTIONS='' echo explicit-witness-override"
	if got != want {
		t.Fatalf("buildWitnessStartCommand = %q, want %q", got, want)
	}
}

func writeAgentStub(t *testing.T, stubDir, name string) {
	t.Helper()

	binDir := filepath.Join(stubDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir bin: %v", err)
	}

	path := filepath.Join(binDir, name)
	stub := []byte("#!/bin/sh\nexit 0\n")
	mode := os.FileMode(0o755)
	if runtime.GOOS == "windows" {
		path += ".cmd"
		stub = []byte("@echo off\r\nexit /b 0\r\n")
		mode = 0o644
	}
	if err := os.WriteFile(path, stub, mode); err != nil {
		t.Fatalf("write %s stub: %v", name, err)
	}

	originalPath := os.Getenv("PATH")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+originalPath)
}
