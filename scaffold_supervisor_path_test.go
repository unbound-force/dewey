package main

import (
	"strings"
	"testing"
)

// TestScaffoldsNameNoSupervisorPath guards the scaffolded commands and
// agents against path tokens that opencode-supervisor treats as protected
// engineer state. Its tool guard scans tool arguments (a command's text is
// the prompt of the task call that runs it) for any token containing
// opencode/supervisor, and no approval unblocks such a call: a command
// naming its config file by path cannot start in full mode (#295).
func TestScaffoldsNameNoSupervisorPath(t *testing.T) {
	protected := []string{"opencode/supervisor", "approvals.json", "external-access.json"}
	check := func(kind string, files map[string]string) {
		for name, body := range files {
			for _, p := range protected {
				if strings.Contains(body, p) {
					t.Errorf("%s %s names %q; describe it in words instead", kind, name, p)
				}
			}
		}
	}
	check("slash command", deweySlashCommands)
	check("agent", deweyAgentDefinitions)
}
