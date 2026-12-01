package tools

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points XDG_CONFIG_HOME at an empty directory for the whole
// package, so no test reads the machine's global dewey config. Handlers
// such as rolling_pr resolve distill calibration (min_theme_size,
// max_new_per_theme) and synthesis settings from that file on every call;
// a value set there would otherwise change what a fixture groups,
// synthesizes, or holds, with CI green and only one machine failing.
// Tests that need a global config still set their own with t.Setenv.
func TestMain(m *testing.M) {
	os.Exit(runIsolated(m))
}

func runIsolated(m *testing.M) int {
	xdg, err := os.MkdirTemp("", "dewey-tools-xdg-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "tools tests: create isolated XDG_CONFIG_HOME:", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(xdg) }()
	if err := os.Setenv("XDG_CONFIG_HOME", xdg); err != nil {
		fmt.Fprintln(os.Stderr, "tools tests: set XDG_CONFIG_HOME:", err)
		return 1
	}
	return m.Run()
}
