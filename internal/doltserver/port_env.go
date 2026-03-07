package doltserver

import (
	"os"
	"strconv"
)

// ResolvePortForEnv resolves the Dolt SQL port to use for this process.
//
// Precedence:
// 1. explicitPort argument (>0)
// 2. GT_DOLT_PORT environment variable
// 3. town-specific config via DefaultConfig(townRoot) when townRoot is set
// 4. DefaultPort
//
// BEADS_DOLT_PORT is intentionally not used as an input source. It is derived
// from the resolved GT port to keep bd and gt in sync and avoid split-brain.
func ResolvePortForEnv(townRoot string, explicitPort int) int {
	if explicitPort > 0 {
		return explicitPort
	}

	if p, ok := parsePort(os.Getenv("GT_DOLT_PORT")); ok {
		return p
	}

	if townRoot != "" {
		if p := DefaultConfig(townRoot).Port; p > 0 {
			return p
		}
	}

	return DefaultPort
}

// NormalizePortEnv resolves the Dolt SQL port and writes both GT_DOLT_PORT and
// BEADS_DOLT_PORT to the resolved value.
func NormalizePortEnv(townRoot string, explicitPort int) int {
	port := ResolvePortForEnv(townRoot, explicitPort)
	portStr := strconv.Itoa(port)
	_ = os.Setenv("GT_DOLT_PORT", portStr)
	_ = os.Setenv("BEADS_DOLT_PORT", portStr)
	return port
}

func parsePort(v string) (int, bool) {
	if v == "" {
		return 0, false
	}
	p, err := strconv.Atoi(v)
	if err != nil || p <= 0 {
		return 0, false
	}
	return p, true
}
