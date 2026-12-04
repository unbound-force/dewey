package tools

// Distill run state (dewey #295 follow-up): the server-side hand-off
// between the scope, group_learners, and rolling_pr MCP tools.
//
// Before this, the distiller agent copied each stage's output into the
// next stage's arguments — about 2,000 identities plus every theme's
// members and decisions. Large payloads passing through the model lost
// data silently (one identity dropped, decisions cut to one per theme)
// and arrived as truncated JSON. The run file keeps those payloads on
// disk: scope records the in-scope set under a short run_id,
// group_learners reads it and records its themes back, and rolling_pr
// reads the themes. The agent only carries the run_id.
//
// A run is pinned to the vault HEAD and the scope it recorded: every
// later stage recomputes both and refuses a stale run with a clear
// error rather than grouping or publishing a scope that has moved.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/unbound-force/dewey/v3/gitref"
)

// distillStateDir is the vault-relative directory holding one run state
// file per scope call. It is a sibling of distillRunsDir, not inside it:
// the run artifacts are append-only audit history, while run state is
// scratch that only the current run's later stages read. Both directories
// carry their own ignore-everything .gitignore (ensureIgnoreAll) so their
// files never show up as untracked changes or get committed by a broad
// `git add`.
const distillStateDir = ".uf/dewey/distill-state"

// distillRunStateSchema is the run state file's JSON schema version.
const distillRunStateSchema = 1

// runIDPattern is the run_id grammar: the scope call's UTC timestamp
// plus 8 random hex digits. Input run_ids are validated against it
// before any path is built, so a run_id can never name a file outside
// distillStateDir.
var runIDPattern = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}-[0-9a-f]{8}$`)

// distillTempPattern is the os.CreateTemp pattern for the atomic writes
// of run state files and run artifacts, so a temp file left by a killed
// process is recognizably the distill pipeline's.
const distillTempPattern = ".distill-*.tmp"

// distillRunStateTTL is how long a run state file is kept. A run is only
// useful until its later stages run (or it goes stale), so recording a
// new run prunes state files and leftover temp files older than this.
const distillRunStateTTL = 7 * 24 * time.Hour

// errStaleRun marks a run whose vault HEAD or scope moved since scope
// recorded it.
var errStaleRun = errors.New("stale distill run")

// distillRunState is the run state file
// (.uf/dewey/distill-state/<run_id>.json).
type distillRunState struct {
	// Schema is the file's JSON schema version.
	Schema int `json:"schema"`
	// RunID names the run; it equals the file's base name.
	RunID string `json:"run_id"`
	// CreatedAt is the scope call's time (UTC).
	CreatedAt time.Time `json:"created_at"`
	// VaultHead is the vault's HEAD commit when scope ran; empty for a
	// vault that is not a git repository.
	VaultHead string `json:"vault_head"`
	// BacklogFrom is the scope call's backlog_from bound, replayed when
	// later stages recompute the scope.
	BacklogFrom string `json:"backlog_from,omitempty"`
	// Provenance is the scope's provenance string.
	Provenance string `json:"provenance"`
	// ScopeDigest is scopeDigest(InScope).
	ScopeDigest string `json:"scope_digest"`
	// InScope is the scope's sorted in-scope identities.
	InScope []string `json:"in_scope"`
	// Grouping is group_learners' output; nil until it runs.
	Grouping *distillRunGrouping `json:"grouping,omitempty"`
}

// distillRunGrouping is group_learners' output as recorded in the run.
// Themes and Deferred together partition the run's in-scope identities:
// every identity is a member of exactly one theme or one deferred theme,
// so grouped + deferred_members == scope_size.
type distillRunGrouping struct {
	// GroupedAt is when group_learners ran (UTC).
	GroupedAt time.Time `json:"grouped_at"`
	// EmbeddingsAvailable mirrors the tool result's field.
	EmbeddingsAvailable bool `json:"embeddings_available"`
	// Themes is the grouping output that opens or updates rolling PRs.
	Themes []Theme `json:"themes"`
	// Deferred lists the new themes held back below
	// distill.min_theme_size; their learnings stay in scope.
	Deferred []DeferredTheme `json:"deferred,omitempty"`
	// MinThemeSize is the distill.min_theme_size the grouping used.
	MinThemeSize int `json:"min_theme_size,omitempty"`
}

// scopeDigest is a sha256 over the sorted in-scope identities, one per
// line — the scope's identity for staleness checks.
func scopeDigest(inScope []string) string {
	sum := sha256.Sum256([]byte(strings.Join(inScope, "\n")))
	return hex.EncodeToString(sum[:])
}

// newRunID returns a fresh run_id for a scope call at now.
func newRunID(now time.Time) (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("distill run: generate run_id: %w", err)
	}
	return now.UTC().Format("20060102T150405") + "-" + hex.EncodeToString(b[:]), nil
}

// distillRunStatePath validates runID and returns its state file path.
func distillRunStatePath(vaultDir, runID string) (string, error) {
	if !runIDPattern.MatchString(runID) {
		return "", fmt.Errorf("distill run: run_id %q is not a run_id the scope tool returned (want YYYYMMDDTHHMMSS-xxxxxxxx)", runID)
	}
	return filepath.Join(vaultDir, distillStateDir, runID+".json"), nil
}

// saveDistillRunState writes state atomically (temp file plus rename)
// so a reader never sees a half-written file, creating the state
// directory and its ignore-everything .gitignore on first use.
func saveDistillRunState(vaultDir string, state distillRunState) error {
	path, err := distillRunStatePath(vaultDir, state.RunID)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := refuseSymlinkedStateDir(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("distill run: create state dir: %w", err)
	}
	if err := ensureIgnoreAll(dir, "Dewey distill run state: scratch, never committed."); err != nil {
		return fmt.Errorf("distill run: write state .gitignore: %w", err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("distill run: marshal state: %w", err)
	}
	return writeFileAtomicWithPattern(path, append(data, '\n'), 0o644, distillTempPattern)
}

// ensureIgnoreAll writes an ignore-everything .gitignore into dir, headed
// by a comment saying why, unless one is already there (a vault that
// chose to track the directory edits or removes it, and Dewey leaves an
// existing file alone).
func ensureIgnoreAll(dir, why string) error {
	ignore := filepath.Join(dir, ".gitignore")
	if _, err := os.Lstat(ignore); !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(ignore, []byte("# "+why+"\n*\n"), 0o644)
}

// refuseSymlinkedStateDir refuses a state directory that is a symlink:
// a symlink committed at that path would send run state (and the
// .gitignore written beside it) outside the vault. A missing directory
// is fine — saveDistillRunState creates it.
func refuseSymlinkedStateDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("distill run: stat state dir: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("distill run: %s is a symlink; refusing to read or write run state through it", distillStateDir)
	}
	return nil
}

// pruneDistillRunStates removes run state files and leftover temp files
// in the state directory last modified before now minus
// distillRunStateTTL, and returns how many it removed. Pruning is best
// effort: a file that cannot be removed is left for the next run.
func pruneDistillRunStates(vaultDir string, now time.Time) int {
	dir := filepath.Join(vaultDir, distillStateDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	cutoff := now.Add(-distillRunStateTTL)
	removed := 0
	for _, e := range entries {
		name := e.Name()
		isState := runIDPattern.MatchString(strings.TrimSuffix(name, ".json")) && strings.HasSuffix(name, ".json")
		isTemp := strings.HasPrefix(name, ".distill-") && strings.HasSuffix(name, ".tmp")
		if !e.Type().IsRegular() || (!isState && !isTemp) {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.ModTime().Before(cutoff) {
			continue
		}
		if os.Remove(filepath.Join(dir, name)) == nil {
			removed++
		}
	}
	return removed
}

// loadDistillRunState reads and decodes the state file for runID.
func loadDistillRunState(vaultDir, runID string) (distillRunState, error) {
	path, err := distillRunStatePath(vaultDir, runID)
	if err != nil {
		return distillRunState{}, err
	}
	if err := refuseSymlinkedStateDir(filepath.Dir(path)); err != nil {
		return distillRunState{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return distillRunState{}, fmt.Errorf("distill run: no run %s in %s — call the scope tool first and pass the run_id it returns", runID, distillStateDir)
		}
		return distillRunState{}, fmt.Errorf("distill run: read run %s: %w", runID, err)
	}
	var state distillRunState
	if err := json.Unmarshal(data, &state); err != nil {
		return distillRunState{}, fmt.Errorf("distill run: decode run %s: %w", runID, err)
	}
	if state.Schema != distillRunStateSchema {
		return distillRunState{}, fmt.Errorf("distill run: run %s has schema %d, want %d — call the scope tool again", runID, state.Schema, distillRunStateSchema)
	}
	if state.RunID != runID {
		return distillRunState{}, fmt.Errorf("distill run: run file %s records run_id %q", runID, state.RunID)
	}
	return state, nil
}

// vaultHead returns the vault's HEAD commit, or "" when the vault is not
// a git repository (or git cannot run) — then HEAD staleness reduces to
// the scope digest check.
func vaultHead(ctx context.Context, run gitref.Runner, vaultDir string) string {
	if run == nil {
		run = gitref.ExecRunner{}
	}
	stdout, _, code, err := run.Run(ctx, vaultDir, []string{"rev-parse", "--verify", "--quiet", "HEAD"})
	if err != nil || code != 0 {
		return ""
	}
	return strings.TrimSpace(stdout)
}

// checkRunFresh refuses a run whose vault HEAD moved or whose scope,
// recomputed now with the run's backlog bound, differs from the one
// recorded. The error wraps errStaleRun and tells the caller to start
// over from the scope tool.
func (d *Distill) checkRunFresh(ctx context.Context, state distillRunState) error {
	if head := vaultHead(ctx, d.gitRunner, d.vaultPath); head != state.VaultHead {
		return fmt.Errorf("%w %s: vault HEAD moved from %s to %s since scope ran — call the scope tool again and use its new run_id",
			errStaleRun, state.RunID, headLabel(state.VaultHead), headLabel(head))
	}
	scope, _, err := d.computeScope(ctx, state.BacklogFrom)
	if err != nil {
		return fmt.Errorf("distill run %s: recompute scope: %w", state.RunID, err)
	}
	if scopeDigest(scope.InScope) != state.ScopeDigest {
		hint := ""
		if state.Provenance == ScopeProvenanceDegraded || scope.Provenance == ScopeProvenanceDegraded {
			// The degraded leg unions in store learnings, which background
			// indexing may still be restoring right after server start.
			hint = " (scope is in degraded filesystem mode, which includes store learnings; if the server just started, background indexing may still be restoring them — wait for it to finish)"
		}
		return fmt.Errorf("%w %s: scope changed since scope ran (%d in scope then, %d now)%s — call the scope tool again and use its new run_id",
			errStaleRun, state.RunID, len(state.InScope), len(scope.InScope), hint)
	}
	return nil
}

// headLabel renders a HEAD commit for staleness messages; "" (no git
// repository) renders as "(none)".
func headLabel(sha string) string {
	if sha == "" {
		return "(none)"
	}
	return shortSHA(sha)
}
