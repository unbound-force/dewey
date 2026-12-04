// Package tools — rolling per-theme pull request management for the
// unattended weekly distill (specs/018-weekly-distill-automation, issue
// #193; contracts/rolling-pr.md).
//
// This file lands the branch-naming vocabulary (FR-011): theme names
// derive from attacker-influenced tags, embedding clusters, and an
// optional LLM judge, so the theme→branch mapping MUST define charset,
// length, and collision handling before any branch is created
// (contracts/rolling-pr.md Branch Sanitization). The PR create/update
// orchestrator grows from this foundation in later phases.
package tools

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/unbound-force/dewey/v3/gitref"
	"github.com/unbound-force/dewey/v3/llm"
)

// DistillBranchPrefix namespaces every rolling distill branch
// (data-model.md RollingPR.branch: dewey-distill/<theme>).
const DistillBranchPrefix = "dewey-distill/"

// Branch sanitization bounds (contracts/rolling-pr.md Branch
// Sanitization): the base truncates to 50 chars, the 8-hex hash suffix
// brings the sanitized segment to at most 59 chars, and the full
// dewey-distill/<sanitized> reference stays under 80.
const (
	// maxSanitizedBaseChars bounds the theme-derived base of a branch
	// name before the hash suffix.
	maxSanitizedBaseChars = 50
	// hashSuffixLen is the length of the sha256(theme)[:8] hex suffix.
	hashSuffixLen = 8
	// maxSanitizedSegmentChars bounds the sanitized segment: base + "-"
	// + hash. A collision suffix may extend it by 2.
	maxSanitizedSegmentChars = maxSanitizedBaseChars + 1 + hashSuffixLen
	// maxDistillBranchChars bounds the full branch reference including
	// the prefix.
	maxDistillBranchChars = 80
	// untaggedThemeFallback replaces a theme whose sanitization is empty.
	untaggedThemeFallback = "untagged"
)

// SanitizeThemeBranch maps a theme name to its sanitized branch segment —
// the <sanitized> of dewey-distill/<sanitized> (FR-011):
//
//   - lowercase, then replace every rune outside [a-z0-9] with "-"
//     (control characters, Unicode, and separators all collapse),
//   - collapse consecutive "-" and trim leading/trailing "-",
//   - fall back to "untagged" when nothing survives,
//   - truncate the base to 50 chars (trimming a trailing "-" the
//     truncation may leave),
//   - append "-" + the first 8 hex chars of sha256(theme), computed over
//     the ORIGINAL theme so near-identical sanitized names stay
//     distinct: "Auth/SSO..Flow" → "auth-sso-flow-<hash>", "/" →
//     "untagged-<hash>", "../../etc/passwd" → "etc-passwd-<hash>", a
//     250-char tag → "<50 chars>-<hash>".
//
// The result always matches [a-z0-9-]+ and never contains "/" or "..",
// so it cannot traverse out of the branch namespace.
func SanitizeThemeBranch(theme string) string {
	segment := normalizeThemeName(theme)
	sum := sha256.Sum256([]byte(theme))
	return segment + "-" + hex.EncodeToString(sum[:])[:hashSuffixLen]
}

// normalizeThemeName is the shared theme-naming base (data-model.md
// Theme.name: sanitized tag/topic): the first four SanitizeThemeBranch
// stages without the branch-only hash suffix. New themes name themselves
// with it, and branches derive from the same normalization, so a theme
// name and its branch segment can never disagree on vocabulary.
func normalizeThemeName(theme string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(theme) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	segment := collapseDashes(b.String())
	if segment == "" {
		segment = untaggedThemeFallback
	}
	if len(segment) > maxSanitizedBaseChars {
		segment = strings.TrimRight(segment[:maxSanitizedBaseChars], "-")
		if segment == "" {
			segment = untaggedThemeFallback
		}
	}
	return segment
}

// collapseDashes collapses runs of "-" to a single "-" and trims
// leading/trailing "-".
func collapseDashes(s string) string {
	var b strings.Builder
	prevDash := false
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			if !prevDash {
				b.WriteByte('-')
			}
			prevDash = true
			continue
		}
		b.WriteByte(s[i])
		prevDash = false
	}
	return strings.Trim(b.String(), "-")
}

// AssignThemeBranches maps every theme name to a distinct
// dewey-distill/<sanitized> branch. Duplicate theme strings are one
// theme and share one branch. The 8-hex hash suffix makes collisions
// between distinct themes negligible, but two themes can still collide —
// a 4-byte hash collision — and on collision the second and later
// themes, in lexicographic order, gain a "-2", "-3", ... suffix
// (contracts/rolling-pr.md Branch Sanitization); the suffix may push the
// segment two chars past the nominal 59-char cap while the full branch
// stays under the 80-char bound.
func AssignThemeBranches(themes []string) map[string]string {
	return assignThemeBranches(themes, SanitizeThemeBranch)
}

// assignThemeBranches is AssignThemeBranches' testable core: segment
// computes each theme's sanitized branch segment, so tests can force the
// hash-collision path without mining a real sha256 collision.
func assignThemeBranches(themes []string, segment func(string) string) map[string]string {
	sorted := append([]string(nil), themes...)
	sort.Strings(sorted)
	assigned := make(map[string]string, len(sorted))
	taken := make(map[string]int, len(sorted)) // segment → collision count
	for _, theme := range sorted {
		if _, done := assigned[theme]; done {
			// Duplicate theme string: the same theme keeps its branch.
			continue
		}
		s := segment(theme)
		if n, collided := taken[s]; collided {
			n++
			taken[s] = n
			// The first taker is unsuffixed, so collisions number from
			// -2 (contracts/rolling-pr.md).
			s = fmt.Sprintf("%s-%d", s, n+1)
		} else {
			taken[s] = 0
		}
		assigned[theme] = DistillBranchPrefix + s
	}
	return assigned
}

// ValidateThemeBranch checks a full dewey-distill/<sanitized> branch
// reference against the FR-011 grammar: the prefix must be present, the
// sanitized segment must be 1..59 chars of [a-z0-9-] (a trailing
// collision suffix may extend it to 61), the full reference must stay
// under 80 chars, and any "/" or ".." in the segment — a traversal
// attempt — is rejected outright.
func ValidateThemeBranch(branch string) error {
	segment, ok := strings.CutPrefix(branch, DistillBranchPrefix)
	if !ok {
		return fmt.Errorf("branch %q must start with %q", branch, DistillBranchPrefix)
	}
	if segment == "" {
		return fmt.Errorf("branch %q has an empty theme segment", branch)
	}
	if len(branch) > maxDistillBranchChars {
		return fmt.Errorf("branch %q exceeds %d chars", branch, maxDistillBranchChars)
	}
	limit := maxSanitizedSegmentChars + 2 // collision suffix allowance
	if len(segment) > limit {
		return fmt.Errorf("branch %q theme segment exceeds %d chars", branch, limit)
	}
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return fmt.Errorf("branch %q segment contains %q outside [a-z0-9-]", branch, string(c))
		}
	}
	if strings.Contains(segment, "..") {
		return fmt.Errorf("branch %q segment contains a traversal", branch)
	}
	return nil
}

// validateAssignedBranches is the runtime leg of the FR-011 Branch
// Sanitization invariant: it re-asserts ValidateThemeBranch's grammar
// over every theme's assigned branch before ManageRollingPRs uses any
// of them. Theme names derive from attacker-influenced tags and
// embedding clusters, and the assigned branch flows into git refspecs,
// so the grammar is asserted rather than assumed of the sanitizer — a
// sanitizer regression (or an assignment path that bypasses
// SanitizeThemeBranch) fails closed before any branch reaches git or a
// dry-run preview reports it. The sanitizer-side invariant is pinned on
// AssignThemeBranches output in rolling_pr_test.go;
// TestValidateAssignedBranches_FailsClosedOnPoisonedAssignment pins
// this leg against a poisoned assignment.
func validateAssignedBranches(names []string, branches map[string]string) error {
	for _, name := range names {
		if err := ValidateThemeBranch(branches[name]); err != nil {
			return fmt.Errorf("distill rolling pr: %w", err)
		}
	}
	return nil
}

// --- Durable run record (FR-021; contracts/scope.md Durable No-Op Record) ---

// distillRunsDir is the vault-relative directory holding one JSON run
// artifact per distill run — the audit surface that exists even when no
// PR does. It is local history on the machine that runs distill: nothing
// commits it, so the directory carries an ignore-everything .gitignore
// and never leaves the checkout dirty (a dirty checkout stalls agents
// that dispatch into it).
const distillRunsDir = ".uf/dewey/distill-runs"

// NoOpReasonEmptyScope is the FR-021 no-op reason for an empty in-scope
// set: the run wrote its artifact and touched nothing else.
const NoOpReasonEmptyScope = "empty scope"

// NoOpReasonSupervisorUnavailable is the FR-021 no-op reason for a run
// that never started: the global opencode-supervisor command-scoped
// profile — the sole authority that may widen the distiller's allowlist
// (FR-016) — is absent or unverifiable. Every `dewey gate
// distill-unattended` refusal records this reason; the fail-closed
// posture is the specified behavior, not a degradation.
const NoOpReasonSupervisorUnavailable = "supervisor command profile unavailable"

// NoOpReasonAllThemesDeferred is the FR-021 no-op reason for a run whose
// every theme was a new theme below distill.min_theme_size: the run
// opened no PR, and its learnings stay in scope for a later run.
const NoOpReasonAllThemesDeferred = "every theme deferred below min_theme_size"

// distillRunRecordSchema is the current DistillRunRecord JSON schema
// version. Consumers that evolve the record shape bump this constant and
// branch on the written value; historical files keep the version they
// were written with, so the append-only history stays interpretable.
// Version 2 added run_id, status, themes_completed, and error: a real
// run's artifact is written before its first theme and rewritten after
// each, so a cancelled run still records what it finished. Version 3
// added merge and audits (#357).
const distillRunRecordSchema = 3

// Run artifact status values (schema 2). No-op records carry none.
const (
	// DistillRunRunning marks a run whose artifact was written before
	// its themes finished; a run left in this state was killed before
	// it could close its artifact.
	DistillRunRunning = "running"
	// DistillRunComplete marks a run that processed every theme.
	DistillRunComplete = "complete"
	// DistillRunIncomplete marks a run that stopped early — cancelled
	// (an MCP timeout) or failed; ThemesCompleted lists what finished.
	DistillRunIncomplete = "incomplete"
)

// DistillRunRecord is the durable run artifact written to
// .uf/dewey/distill-runs/<YYYYMMDD-HHMMSS>.json (FR-021). On no-op paths
// — no PR, no comment — this artifact is the run's sole audit surface, so
// every distill run writes exactly one.
type DistillRunRecord struct {
	// Schema is the record's JSON schema version (3 today) so future
	// field changes remain distinguishable across the append-only
	// history.
	Schema int `json:"schema"`
	// RunAt is the run's start time (UTC).
	RunAt time.Time `json:"run_at"`
	// RunID is the scope tool's run_id the run read its themes from;
	// empty for no-op records and for runs given themes directly.
	RunID string `json:"run_id,omitempty"`
	// Status is DistillRunRunning, DistillRunComplete, or
	// DistillRunIncomplete on rolling_pr runs; empty on no-op records.
	Status string `json:"status,omitempty"`
	// ScopeSize is len(in_scope) at scope computation time.
	ScopeSize int `json:"scope_size"`
	// Themes lists the theme names the run grouped, sorted.
	Themes []string `json:"themes"`
	// ThemesCompleted lists the themes the run finished, sorted; on an
	// incomplete run it is the part of Themes that got done.
	ThemesCompleted []string `json:"themes_completed,omitempty"`
	// PRsTouched lists the rolling PR branches the run created or
	// updated, sorted.
	PRsTouched []string `json:"prs_touched"`
	// NoOpReason carries the FR-021 reason on no-op runs; empty on runs
	// that opened or updated PRs.
	NoOpReason string `json:"no_op_reason,omitempty"`
	// DeferredThemes lists the new themes the run held back below
	// distill.min_theme_size, sorted; their learnings stay in scope.
	DeferredThemes []string `json:"deferred_themes,omitempty"`
	// Error is the failure that stopped an incomplete run.
	Error string `json:"error,omitempty"`
	// Merge is the run's merge mode, distill.merge (#357): "human" or
	// "auto"; empty on no-op records.
	Merge string `json:"merge,omitempty"`
	// Audits maps each theme the run wrote to its citation audit
	// (#357): the loop's health metric across runs.
	Audits map[string]*CitationAudit `json:"audits,omitempty"`
}

// WriteDistillRunArtifact writes record to the vault's distill-runs
// directory as <YYYYMMDD-HHMMSS>.json (record.RunAt, UTC) and returns the
// written path. Run artifacts are append-only audit history: a
// same-second collision appends a -2, -3, … suffix rather than
// overwriting the earlier record.
func WriteDistillRunArtifact(vaultDir string, record DistillRunRecord) (string, error) {
	dir := filepath.Join(vaultDir, distillRunsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("distill run artifact: create dir: %w", err)
	}
	if err := ensureIgnoreAll(dir, "Dewey distill run records: local audit history, never committed."); err != nil {
		return "", fmt.Errorf("distill run artifact: write .gitignore: %w", err)
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return "", fmt.Errorf("distill run artifact: marshal: %w", err)
	}
	base := record.RunAt.UTC().Format("20060102-150405")
	for n := 1; ; n++ {
		name := base + ".json"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.json", base, n)
		}
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			if os.IsExist(err) {
				continue // same-second collision: next suffix
			}
			return "", fmt.Errorf("distill run artifact: create: %w", err)
		}
		if _, err := f.Write(append(data, '\n')); err != nil {
			_ = f.Close()
			return "", fmt.Errorf("distill run artifact: write: %w", err)
		}
		if err := f.Close(); err != nil {
			return "", fmt.Errorf("distill run artifact: close: %w", err)
		}
		return path, nil
	}
}

// RewriteDistillRunArtifact replaces the artifact at path — one
// WriteDistillRunArtifact created — with record, atomically, so a
// reader (or a process killed mid-write) never leaves a torn file. The
// running rolling_pr run uses it to keep its artifact current theme by
// theme.
func RewriteDistillRunArtifact(path string, record DistillRunRecord) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("distill run artifact: marshal: %w", err)
	}
	if err := writeFileAtomicWithPattern(path, append(data, '\n'), 0o644, distillTempPattern); err != nil {
		return fmt.Errorf("distill run artifact: %w", err)
	}
	return nil
}

// RecordNoOpDistillRun writes the FR-021 no-op artifact for an empty
// scope and returns the artifact path. The pipeline's empty-scope exit:
// the caller computes scope, sees InScope == ∅, records this artifact,
// and exits without opening or updating any PR and without commenting on
// the distill issue. Refuses a non-empty scope fail-closed — recording a
// no-op while learnings wait in scope would hide them from every audit
// surface at once.
func RecordNoOpDistillRun(vaultDir string, scope ScopeSet) (string, error) {
	if !scope.Empty {
		return "", fmt.Errorf("distill run artifact: no-op record for non-empty scope (%d in scope)", len(scope.InScope))
	}
	record := DistillRunRecord{
		Schema:     distillRunRecordSchema,
		RunAt:      time.Now().UTC(),
		ScopeSize:  0,
		Themes:     []string{},
		PRsTouched: []string{},
		NoOpReason: NoOpReasonEmptyScope,
	}
	return WriteDistillRunArtifact(vaultDir, record)
}

// RecordDeferredDistillRun writes the FR-021 no-op artifact for a run
// whose every theme was deferred below distill.min_theme_size, and
// returns the artifact path. The run opened no PR; the record names the
// deferred themes and counts their learnings in ScopeSize, since they
// were the run's whole scope. Refuses an empty deferred list — that is
// not a deferral, and the empty-scope no-op has its own record.
func RecordDeferredDistillRun(vaultDir, runID string, deferred []DeferredTheme) (string, error) {
	if len(deferred) == 0 {
		return "", fmt.Errorf("distill run artifact: deferred no-op record with no deferred themes")
	}
	record := DistillRunRecord{
		Schema:         distillRunRecordSchema,
		RunAt:          time.Now().UTC(),
		RunID:          runID,
		ScopeSize:      deferredMemberCount(deferred),
		Themes:         []string{},
		PRsTouched:     []string{},
		NoOpReason:     NoOpReasonAllThemesDeferred,
		DeferredThemes: deferredThemeNames(deferred),
	}
	return WriteDistillRunArtifact(vaultDir, record)
}

// --- Rolling PR orchestration (T029-T035; contracts/rolling-pr.md) ---

// GhRunner runs gh CLI invocations for the rolling-PR pipeline. The seam
// mirrors gitref.Runner — argv arrays, never a shell string — so tests
// drive PR state through a fake without the GitHub API.
type GhRunner interface {
	// Run executes gh with args in dir. Semantics match gitref.Runner:
	// err is non-nil only when gh could not run at all; a non-zero exit
	// is reported through code together with stderr.
	Run(ctx context.Context, dir string, args []string) (stdout, stderr string, code int, err error)
}

// GhExecRunner is the production GhRunner: the gh binary run in dir with
// exec.CommandContext, so the parent context's deadline kills a hung gh.
type GhExecRunner struct{}

// Run implements GhRunner by executing the gh binary in dir.
func (GhExecRunner) Run(ctx context.Context, dir string, args []string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && ctx.Err() == nil {
		// A non-zero exit is an answer from gh, not a failure to run it.
		return stdout.String(), stderr.String(), exitErr.ExitCode(), nil
	}
	if err != nil {
		if cerr := ctx.Err(); cerr != nil {
			return "", stderr.String(), -1, fmt.Errorf("gh %s: %w", strings.Join(args, " "), cerr)
		}
		return "", stderr.String(), -1, fmt.Errorf("gh %s: %w", strings.Join(args, " "), err)
	}
	return stdout.String(), stderr.String(), 0, nil
}

// OpenDistillPR is one open pull request on a dewey-distill/* branch.
type OpenDistillPR struct {
	// Number is the GitHub pull-request number.
	Number int `json:"number"`
	// HeadRefName is the PR's head branch (dewey-distill/<sanitized>).
	HeadRefName string `json:"headRefName"`
}

// ListOpenDistillPRs lists the repository's open dewey-distill PRs
// (contracts/rolling-pr.md Input: gh pr list --label dewey-distill
// --state open). One call per run — every theme's create-or-update
// decision reads this snapshot, so the snapshot is taken after scope and
// grouping, as late as possible before the per-theme work.
func ListOpenDistillPRs(ctx context.Context, gh GhRunner, dir string) ([]OpenDistillPR, error) {
	if gh == nil {
		return nil, fmt.Errorf("distill rolling pr: gh runner is nil")
	}
	stdout, stderr, code, err := gh.Run(ctx, dir, []string{
		"pr", "list", "--label", "dewey-distill", "--state", "open",
		"--json", "number,headRefName", "--limit", "100",
	})
	if err != nil {
		return nil, fmt.Errorf("distill rolling pr: gh pr list: %w", err)
	}
	if code != 0 {
		return nil, fmt.Errorf("distill rolling pr: gh pr list exited %d: %s", code, strings.TrimSpace(stderr))
	}
	var prs []OpenDistillPR
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &prs); err != nil {
		return nil, fmt.Errorf("distill rolling pr: parse gh pr list output: %w", err)
	}
	return prs, nil
}

// Rolling PR outcome states (data-model.md RollingPR transitions).
const (
	// RollingPRCreated marks a theme whose PR was opened this run.
	RollingPRCreated = "created"
	// RollingPRUpdated marks a theme whose open PR received new commits.
	RollingPRUpdated = "updated"
	// RollingPRUntouched marks a theme whose open PR needed no changes —
	// no new learnings, no hygiene edits: no commit, no push, no body
	// edit (FR-011 edge case; SC-004 branch SHA stability).
	RollingPRUntouched = "untouched"
	// RollingPRConflict marks a theme whose rebase conflicted: the PR is
	// labeled needs-human-resolution, its body lists the conflict files,
	// and the remote branch is left at its pre-rebase state so no human
	// change is dropped (FR-015).
	RollingPRConflict = "conflict"
	// RollingPRSkipped marks a theme whose article could not be
	// synthesized (no provider, a provider failure, or output that failed
	// verification): nothing was written or pushed, its PR (if any) was
	// left as it was, and its learnings stay in scope for a later run
	// (#328: raw learning text is never committed instead).
	RollingPRSkipped = "skipped"
	// RollingPRWouldCreate marks a dry-run theme whose PR a real run
	// would open: no open PR exists for its branch, and the preview
	// performed no mutation (no branch, no article, no push).
	RollingPRWouldCreate = "would_create"
	// RollingPRWouldUpdate marks a dry-run theme whose open PR a real
	// run would update in place (rebase, regenerate, push). The preview
	// performed no mutation.
	RollingPRWouldUpdate = "would_update"
)

// distillCompiledBy is the constant compiled_by marker identifying
// rolling draft articles.
const distillCompiledBy = "dewey-distill-auto"

// RollingPROptions configures one rolling-PR run.
type RollingPROptions struct {
	// VaultDir is the vault root — the git repository whose branches
	// carry the rolling PRs.
	VaultDir string
	// GitRunner runs git; nil selects gitref.ExecRunner.
	GitRunner gitref.Runner
	// GhRunner runs gh; nil selects GhExecRunner.
	GhRunner GhRunner
	// Remote is the git remote holding dewey-distill branches; empty
	// selects "origin".
	Remote string
	// BaseSHA pins the base every branch is created from and rebased
	// onto; empty selects the vault's HEAD at run start.
	BaseSHA string
	// DistillerName is the commit author identifying machine commits;
	// commits by any other author are human commits whose history the
	// rebase must preserve (research.md D-005). Empty selects "Dewey
	// Distiller".
	DistillerName string
	// DistillerEmail pairs with DistillerName in commit authorship.
	DistillerEmail string
	// Synthesizer writes each theme's article from the article it joins
	// and the theme's new learnings (#328, FR-012). A real run requires
	// one; a dry run does not use it.
	Synthesizer llm.Synthesizer
	// MaxNewPerTheme caps how many new learnings one run synthesizes
	// into a theme's article (distill.max_new_per_theme); the rest stay
	// in scope for a later run. Zero or less selects the default.
	MaxNewPerTheme int
	// Now stamps compiled_at on synthesized articles; nil selects
	// time.Now.
	Now func() time.Time
	// Merge is distill.merge: DistillMergeHuman (empty selects it) keeps
	// every PR behind human-gate; DistillMergeAuto leaves it off, so
	// tooling may merge a PR whose citation audit passed (#357).
	Merge string
	// AuditSample is how many new cited sentences per theme the citation
	// audit judges; zero or less turns the audit off.
	AuditSample int
}

// RollingPRResult reports one theme's rolling-PR outcome: the branch and
// PR touched, the terminal state, and the invariants the run preserved.
type RollingPRResult struct {
	// Theme is the theme's name.
	Theme string `json:"theme"`
	// Branch is the full dewey-distill/<sanitized> reference.
	Branch string `json:"branch"`
	// PRNumber is the GitHub PR number (0 never happens in practice:
	// every non-conflict path ends with a PR).
	PRNumber int `json:"pr_number"`
	// State is one of RollingPRCreated, RollingPRUpdated,
	// RollingPRUntouched, RollingPRConflict; a dry run reports
	// RollingPRWouldCreate or RollingPRWouldUpdate instead.
	State string `json:"state"`
	// Labels lists the PR's labels after the run.
	Labels []string `json:"labels"`
	// HeadSHA is the branch tip after the run (the remote tip for
	// untouched and conflict states — the run pushed nothing).
	HeadSHA string `json:"head_sha"`
	// HumanCommitsPreserved reports whether every human commit present
	// before the run is still present after it (SC-006).
	HumanCommitsPreserved bool `json:"human_commits_preserved"`
	// ConflictFiles lists the files that conflicted during rebase
	// (conflict state only).
	ConflictFiles []string `json:"conflict_files,omitempty"`
	// SkippedFiles lists regenerated files the run refused to overwrite
	// because a human commit last touched them (FR-015 regeneration
	// guard).
	SkippedFiles []string `json:"skipped_files,omitempty"`
	// TierWritten is the tier the run wrote — always draft (FR-012);
	// the field makes the invariant auditable per result.
	TierWritten string `json:"tier_written"`
	// Held counts new learnings left in scope for a later run: past the
	// per-run cap, or not cited by the synthesized article.
	Held int `json:"held,omitempty"`
	// Reason says why a theme was skipped (skipped state only).
	Reason string `json:"reason,omitempty"`
	// Audit is the theme's citation audit (#357); nil when the run wrote
	// no new cited sentence or the audit is off.
	Audit *CitationAudit `json:"audit,omitempty"`
}

// RollingPRInput carries one run's grouping output plus the texts and
// lint findings the PRs render from.
type RollingPRInput struct {
	// Themes is the grouping output — one rolling PR per theme.
	Themes []Theme
	// Texts maps learning identity → full file content
	// (CollectGroupInput's Texts): the article render input and the
	// base content hygiene edits apply to.
	Texts map[string]string
	// Lint optionally maps theme name → lint finding lines for the
	// review queue body (#147 anchor_drift / embedding_gap).
	Lint map[string][]string
	// DryRun selects the output-only preview (the /dewey-distill-auto
	// --dry-run flag, FR-020 backlog preview): the run enforces the same
	// clean-tracked-tree precondition and resolves the same open-PR
	// mapping a real run would, but performs no mutation — no branch
	// checkout, no article write, no push, no PR create or edit — and
	// returns one would-be result per theme (RollingPRWouldCreate or
	// RollingPRWouldUpdate). A dry run records no durable run artifact:
	// the preview result is the run's entire output.
	DryRun bool
	// OnThemeDone, when non-nil, is called after each theme a real run
	// finishes, in processing order, before the next theme starts — the
	// hook that lets the caller record progress a later cancellation
	// would otherwise lose. Dry runs never call it.
	OnThemeDone func(RollingPRResult)
}

// gitEnv bundles one run's resolved options so every helper shares the
// same resolved seams (dependency injection, CS-007).
type gitEnv struct {
	dir        string
	git        gitref.Runner
	gh         GhRunner
	remote     string
	baseSHA    string
	baseBranch string // original branch name; "" when detached
	name       string
	email      string
	// headOwner is the GitHub owner of the push remote, resolved once
	// ("" when the remote URL names none); labelsEnsured records the
	// PR labels already made sure of this run.
	headOwner     *string
	labelsEnsured map[string]bool
	// synth, maxNew, and now drive article synthesis (#328).
	synth  llm.Synthesizer
	maxNew int
	now    func() time.Time
	// merge and auditSample are distill.merge and distill.audit_sample
	// (#357).
	merge       string
	auditSample int
}

// runGit runs one git command, translating a non-zero exit into an error
// carrying stderr.
func (e *gitEnv) runGit(ctx context.Context, args ...string) (string, error) {
	stdout, _, code, err := e.runGitCode(ctx, args...)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", fmt.Errorf("distill rolling pr: git %s exited %d", strings.Join(args, " "), code)
	}
	return stdout, nil
}

// runGitCode runs one git command and reports its exit code; err is
// non-nil only when git could not run at all. Callers that need to
// branch on the exit (push leases, rebase conflicts) use this form.
func (e *gitEnv) runGitCode(ctx context.Context, args ...string) (string, string, int, error) {
	stdout, stderr, code, err := e.git.Run(ctx, e.dir, args)
	if err != nil {
		return "", stderr, code, fmt.Errorf("distill rolling pr: git %s: %w", strings.Join(args, " "), err)
	}
	return stdout, stderr, code, nil
}

// ManageRollingPRs creates or updates one rolling PR per theme
// (contracts/rolling-pr.md Behavior): each theme maps to its
// dewey-distill/<sanitized> branch; a theme with an open PR is updated
// in place (rebase preserving human commits, regenerated draft articles,
// review-queue body, force-with-lease push), a theme without one gets a
// fresh branch, draft articles, and a human-gate PR. The vault's working
// tree must be clean of tracked modifications — the run checks out
// branches in the vault, so uncommitted edits would ride along — and the
// original branch is restored when the run ends. Empty updates leave
// their PR untouched (no commit, no push, no body edit — SC-004), and no
// path ever writes tier: validated (FR-012; GuardDistillTier asserts the
// draft tier at the article render).
func ManageRollingPRs(ctx context.Context, opts RollingPROptions, input RollingPRInput) ([]RollingPRResult, error) {
	env, err := newGitEnv(opts)
	if err != nil {
		return nil, err
	}
	restore, err := prepareDistillRun(ctx, env, opts)
	if err != nil {
		return nil, err
	}
	defer restore()

	openPRs, err := ListOpenDistillPRs(ctx, env.gh, env.dir)
	if err != nil {
		return nil, err
	}
	openByBranch := make(map[string]OpenDistillPR, len(openPRs))
	for _, pr := range openPRs {
		openByBranch[pr.HeadRefName] = pr
	}

	themes := append([]Theme(nil), input.Themes...)
	sort.Slice(themes, func(i, j int) bool { return themes[i].Name < themes[j].Name })
	names := themeNames(themes)
	branches := AssignThemeBranches(names)
	// Defense in depth (FR-011, contracts/rolling-pr.md Branch
	// Sanitization): the assigned branches flow into git refspecs, so
	// the grammar is asserted over the assignment at runtime rather
	// than assumed of the sanitizer — a regression fails closed here,
	// before any branch reaches git or a dry-run preview reports it.
	if err := validateAssignedBranches(names, branches); err != nil {
		return nil, err
	}

	// Dry run (the --dry-run preview): the preconditions above ran —
	// a dirty tracked tree fails here exactly as a real run would, so a
	// passing preview means an executable run — and the open-PR mapping
	// is resolved, but no theme is touched: one would-be result per
	// theme is the entire output.
	if input.DryRun {
		results := make([]RollingPRResult, 0, len(themes))
		for _, theme := range themes {
			branch := branches[theme.Name]
			result := RollingPRResult{
				Theme:       theme.Name,
				Branch:      branch,
				State:       RollingPRWouldCreate,
				Labels:      []string{"human-gate"},
				TierWritten: "draft",
			}
			if pr, ok := openByBranch[branch]; ok {
				result.State = RollingPRWouldUpdate
				result.PRNumber = pr.Number
			}
			results = append(results, result)
		}
		return results, nil
	}

	// A real run synthesizes every article (#328, FR-012): without a
	// synthesizer it refuses before touching any branch, rather than
	// committing raw learning text.
	if env.synth == nil {
		return nil, fmt.Errorf("distill rolling pr: no synthesis provider is configured; rolling PRs carry synthesized articles (configure synthesis in config.yaml — see dewey doctor)")
	}

	var results []RollingPRResult
	for _, theme := range themes {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("distill rolling pr: stopped before theme %q: %w", theme.Name, err)
		}
		result, err := env.manageOneTheme(ctx, theme, branches[theme.Name], openByBranch, input)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
		if input.OnThemeDone != nil {
			input.OnThemeDone(result)
		}
	}
	return results, nil
}

// newGitEnv validates the run's options and builds the resolved git
// environment: injected seams or their exec defaults, the remote, and
// the distiller's author identity.
func newGitEnv(opts RollingPROptions) (*gitEnv, error) {
	if opts.VaultDir == "" {
		return nil, fmt.Errorf("distill rolling pr: vault dir is empty")
	}
	info, err := os.Stat(opts.VaultDir)
	if err != nil {
		return nil, fmt.Errorf("distill rolling pr: stat vault dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("distill rolling pr: vault dir %s is not a directory", opts.VaultDir)
	}
	env := &gitEnv{
		dir:    opts.VaultDir,
		git:    opts.GitRunner,
		gh:     opts.GhRunner,
		name:   opts.DistillerName,
		email:  opts.DistillerEmail,
		synth:  opts.Synthesizer,
		maxNew: opts.MaxNewPerTheme,
		now:    opts.Now,

		merge:       opts.Merge,
		auditSample: opts.AuditSample,
	}
	if env.merge != DistillMergeAuto {
		env.merge = DistillMergeHuman
	}
	if env.now == nil {
		env.now = time.Now
	}
	if env.git == nil {
		env.git = gitref.ExecRunner{}
	}
	if env.gh == nil {
		env.gh = GhExecRunner{}
	}
	env.remote = opts.Remote
	if env.remote == "" {
		env.remote = "origin"
	}
	if env.name == "" {
		env.name = "Dewey Distiller"
	}
	if env.email == "" {
		env.email = "distiller@dewey.invalid"
	}
	return env, nil
}

// prepareDistillRun enforces the clean-tree precondition and resolves
// the run's base: the base SHA (explicit option or HEAD) and the
// original branch the returned restore closure checks out when the run
// ends. The run checks out branches in the vault: tracked but
// uncommitted edits would be carried or clobbered. Untracked files
// (run artifacts) do not block branch switches.
func prepareDistillRun(ctx context.Context, env *gitEnv, opts RollingPROptions) (func(), error) {
	if out, err := env.runGit(ctx, "status", "--porcelain", "--untracked-files=no"); err != nil {
		return nil, err
	} else if strings.TrimSpace(out) != "" {
		return nil, fmt.Errorf("distill rolling pr: vault has uncommitted tracked changes; commit or stash before distilling")
	}
	env.baseSHA = opts.BaseSHA
	if env.baseSHA == "" {
		out, err := env.runGit(ctx, "rev-parse", "HEAD")
		if err != nil {
			return nil, err
		}
		env.baseSHA = strings.TrimSpace(out)
	}
	origRef, err := env.runGit(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, err
	}
	env.baseBranch = strings.TrimSpace(origRef)
	restore := func() {
		if env.baseBranch == "" || env.baseBranch == "HEAD" {
			_, _ = env.runGit(context.Background(), "checkout", env.baseSHA)
			return
		}
		_, _ = env.runGit(context.Background(), "checkout", env.baseBranch)
	}
	return restore, nil
}

// manageOneTheme dispatches one theme: the update path when its branch
// has an open PR, the create path otherwise.
func (e *gitEnv) manageOneTheme(ctx context.Context, theme Theme, branch string, openByBranch map[string]OpenDistillPR, input RollingPRInput) (RollingPRResult, error) {
	pr, open := openByBranch[branch]
	var result RollingPRResult
	var err error
	if open {
		result, err = e.updateThemePR(ctx, theme, branch, pr, input, false)
	} else {
		result, err = e.createThemePR(ctx, theme, branch, input, false)
	}
	// A theme whose synthesis failed is skipped, not fatal: synthesis
	// runs before anything is written, so the theme left no change, and
	// the run goes on with the next theme.
	if se, ok := asThemeSynthesisError(err); ok {
		scopeLogger.Warn("distill rolling pr: theme skipped", "theme", theme.Name, "reason", se.reason)
		return RollingPRResult{
			Theme:                 theme.Name,
			Branch:                branch,
			PRNumber:              pr.Number,
			State:                 RollingPRSkipped,
			HumanCommitsPreserved: true,
			TierWritten:           DistillTierDraft,
			Reason:                se.reason,
		}, nil
	}
	return result, err
}

// createThemePR lands one theme with no open PR (contracts/rolling-pr.md
// step 3): branch from the base, draft articles plus hygiene, PR opened
// with the review-queue body and the human-gate label. A remote branch
// left over from a closed PR is force-replaced under a lease on its
// current tip — a fresh PR, never a reopen (step 5). A push whose lease
// goes stale (a racing run landed first) or a gh pr create that finds a
// PR the snapshot missed retries once through the update path (the
// contract's Concurrency clause); retried marks the second attempt.
func (e *gitEnv) createThemePR(ctx context.Context, theme Theme, branch string, input RollingPRInput, retried bool) (RollingPRResult, error) {
	// The lease baseline: the remote branch's current tip, or empty when
	// it does not exist (an empty expect means "must not exist").
	remoteSHA, err := e.remoteBranchSHA(ctx, branch)
	if err != nil {
		return RollingPRResult{}, err
	}
	if _, err := e.runGit(ctx, "checkout", "-B", branch, e.baseSHA); err != nil {
		return RollingPRResult{}, err
	}
	written, article, err := e.writeThemeFiles(ctx, theme, input, nil, nil)
	if err != nil {
		return RollingPRResult{}, err
	}
	committed, err := e.commitTheme(ctx, theme, written)
	if err != nil {
		return RollingPRResult{}, err
	}
	if !committed {
		// Every member dropped at the sanitization gate and no hygiene
		// edit applied: nothing citable, nothing to review. No branch
		// is pushed and no PR opened — the members stay in scope and
		// resurface next run until a human resolves them.
		scopeLogger.Warn("distill rolling pr: theme produced no citable content; skipped",
			"theme", theme.Name, "dropped", len(theme.Members))
		return RollingPRResult{
			Theme:       theme.Name,
			Branch:      branch,
			State:       RollingPRUntouched,
			Held:        len(article.Held),
			TierWritten: DistillTierDraft,
		}, nil
	}
	return e.publishCreatedBranch(ctx, theme, branch, article, input, remoteSHA, retried)
}

// publishCreatedBranch pushes the committed branch and opens its PR.
// Both create races — a leased push that went stale because a racing
// run landed the branch first, and a gh create refused because the
// racing run's PR already exists — convert into a single retry through
// the update path against the winner's PR (the one-PR-per-theme
// invariant without looping). Any other failure, or a retry already
// spent, propagates as an error.
func (e *gitEnv) publishCreatedBranch(ctx context.Context, theme Theme, branch string, article ReviewQueueArticle, input RollingPRInput, remoteSHA string, retried bool) (RollingPRResult, error) {
	if err := e.pushBranch(ctx, branch, remoteSHA); err != nil {
		if retried || !isStalePush(err) {
			return RollingPRResult{}, err
		}
		// A racing run created the branch first: our checkout would
		// clobber nothing of theirs (our commit is local), so retry
		// through the update path against the winner's PR.
		return e.retryAsUpdate(ctx, theme, branch, input)
	}
	number, err := e.createPR(ctx, theme, branch, article)
	if err != nil {
		if retried || !isPRAlreadyExists(err) {
			return RollingPRResult{}, err
		}
		// gh refuses a second open PR for a branch: a racing run's PR
		// exists. Retry as update against it.
		return e.retryAsUpdate(ctx, theme, branch, input)
	}
	return e.createdResult(ctx, theme, branch, number, article)
}

// createdResult assembles the created-state result: the pushed branch
// tip, the PR number, the held-learning count, and the run's labels.
func (e *gitEnv) createdResult(ctx context.Context, theme Theme, branch string, number int, article ReviewQueueArticle) (RollingPRResult, error) {
	head, err := e.runGit(ctx, "rev-parse", "HEAD")
	if err != nil {
		return RollingPRResult{}, err
	}
	scopeLogger.Info("distill rolling pr: opened", "theme", theme.Name, "branch", branch, "pr", number)
	return RollingPRResult{
		Theme:                 theme.Name,
		Branch:                branch,
		PRNumber:              number,
		State:                 RollingPRCreated,
		Labels:                e.createLabels(article.Audit),
		HeadSHA:               strings.TrimSpace(head),
		HumanCommitsPreserved: true,
		Held:                  len(article.Held),
		TierWritten:           DistillTierDraft,
		Audit:                 article.Audit,
	}, nil
}

// retryAsUpdate re-runs a theme whose create lost a race: re-list the
// open PRs, and where the winner's PR exists run the update path; the
// single retry keeps the racing-run invariant (one PR per theme) without
// looping.
func (e *gitEnv) retryAsUpdate(ctx context.Context, theme Theme, branch string, input RollingPRInput) (RollingPRResult, error) {
	openPRs, err := ListOpenDistillPRs(ctx, e.gh, e.dir)
	if err != nil {
		return RollingPRResult{}, err
	}
	for _, pr := range openPRs {
		if pr.HeadRefName == branch {
			scopeLogger.Warn("distill rolling pr: racing create detected, updating the winner's PR", "branch", branch)
			return e.updateThemePR(ctx, theme, branch, pr, input, true)
		}
	}
	return RollingPRResult{}, fmt.Errorf("distill rolling pr: push lease went stale but no open PR exists for %s", branch)
}

// updateThemePR updates a theme's open PR (contracts/rolling-pr.md step
// 2): fetch the branch, decide pre-checkout whether anything the run
// writes would change (nothing changes → untouched, SC-004), rebase onto
// the base preserving human commits, write the files the regeneration
// guard allows, commit, force-with-lease push, and edit the PR body. A
// rebase conflict aborts the rebase, labels the PR
// needs-human-resolution, and pushes nothing (FR-015).
func (e *gitEnv) updateThemePR(ctx context.Context, theme Theme, branch string, pr OpenDistillPR, input RollingPRInput, retried bool) (RollingPRResult, error) {
	if _, err := e.runGit(ctx, "fetch", e.remote, fmt.Sprintf("+%s:refs/remotes/%s/%s", branch, e.remote, branch)); err != nil {
		return RollingPRResult{}, err
	}
	tracking := fmt.Sprintf("refs/remotes/%s/%s", e.remote, branch)
	remoteSHAOut, err := e.runGit(ctx, "rev-parse", tracking)
	if err != nil {
		return RollingPRResult{}, err
	}
	remoteSHA := strings.TrimSpace(remoteSHAOut)

	// Pre-checkout analysis: the regeneration guard (which paths a human
	// commit last touched) and the emptiness check (would anything the
	// run writes differ from the branch's current content).
	plan, err := e.planThemeWrites(ctx, theme, input, tracking)
	if err != nil {
		return RollingPRResult{}, err
	}
	if !plan.hasChanges && len(plan.skipped) == 0 {
		// SC-004: no new learnings and no pending hygiene — the PR is
		// left untouched: no checkout, no commit, no push, no body edit.
		return RollingPRResult{
			Theme:                 theme.Name,
			Branch:                branch,
			PRNumber:              pr.Number,
			State:                 RollingPRUntouched,
			Labels:                e.gateLabels(),
			HeadSHA:               remoteSHA,
			HumanCommitsPreserved: true,
			TierWritten:           DistillTierDraft,
		}, nil
	}

	if _, err := e.runGit(ctx, "checkout", "-B", branch, tracking); err != nil {
		return RollingPRResult{}, err
	}
	humanBefore, err := e.humanCommitSubjects(ctx, tracking)
	if err != nil {
		return RollingPRResult{}, err
	}

	// Rebase onto the run's base, preserving every commit (human and
	// machine). A conflict surfaces the files and leaves the remote
	// branch untouched: the human resolves interactively, where the
	// conflict markers are actually usable — an unattended run must
	// never leave the vault mid-rebase with the MCP server holding the
	// store lock.
	if _, stderr, code, err := e.runGitCode(ctx, "rebase", e.baseSHA); err != nil {
		return RollingPRResult{}, err
	} else if code != 0 {
		return e.conflictPath(ctx, theme, branch, pr, input, plan, stderr, remoteSHA)
	}
	return e.finalizeThemeUpdate(ctx, theme, branch, pr, input, plan, remoteSHA, humanBefore, retried)
}

// finalizeThemeUpdate performs the update path's post-rebase tail:
// write the theme's files, commit — or treat nothing-staged as the
// untouched state with its skip notes — push under the lease (retrying
// once when a racing run moved the remote), verify the human commits
// survived the rebase, and edit the PR body.
func (e *gitEnv) finalizeThemeUpdate(ctx context.Context, theme Theme, branch string, pr OpenDistillPR, input RollingPRInput, plan themeWritePlan, remoteSHA string, humanBefore []string, retried bool) (RollingPRResult, error) {
	written, article, err := e.writeThemeFiles(ctx, theme, input, plan.skipped, plan.existingCited)
	if err != nil {
		return RollingPRResult{}, err
	}
	result := RollingPRResult{
		Theme:        theme.Name,
		Branch:       branch,
		PRNumber:     pr.Number,
		Labels:       []string{LabelDeweyDistill},
		SkippedFiles: sortedBoolKeys(plan.skipped),
		Held:         len(article.Held),
		TierWritten:  DistillTierDraft,
		Audit:        article.Audit,
	}
	committed, err := e.commitTheme(ctx, theme, written)
	if err != nil {
		return RollingPRResult{}, err
	}

	// Nothing staged after the rebase merged base changes: the content
	// the run writes already matches the branch. No push — the PR's
	// head stays at remoteSHA (SC-004: an unchanged render must not
	// move the SHA). A regeneration-guard skip still needs its review
	// surface: the body notes the refusal and the PR gains the
	// needs-human-resolution label (FR-015).
	if !committed {
		result.State = RollingPRUntouched
		result.HumanCommitsPreserved = true
		result.HeadSHA = remoteSHA
		if len(plan.skipped) > 0 {
			labels, err := e.editPRBody(ctx, pr.Number, article, true)
			if err != nil {
				return RollingPRResult{}, err
			}
			result.Labels = labels
		}
		return result, nil
	}

	retry, err := e.pushUpdatedBranch(ctx, branch, remoteSHA, retried)
	if err != nil {
		return RollingPRResult{}, err
	}
	if retry {
		return e.updateThemePR(ctx, theme, branch, pr, input, true)
	}

	humanAfter, err := e.humanCommitSubjects(ctx, "HEAD")
	if err != nil {
		return RollingPRResult{}, err
	}
	head, err := e.runGit(ctx, "rev-parse", "HEAD")
	if err != nil {
		return RollingPRResult{}, err
	}
	result.State = RollingPRUpdated
	result.HeadSHA = strings.TrimSpace(head)
	result.HumanCommitsPreserved = subjectsPreserved(humanBefore, humanAfter)

	labels, err := e.editPRBody(ctx, pr.Number, article, len(plan.skipped) > 0)
	if err != nil {
		return RollingPRResult{}, err
	}
	result.Labels = labels
	scopeLogger.Info("distill rolling pr: updated", "theme", theme.Name, "branch", branch, "pr", pr.Number,
		"human_commits_preserved", result.HumanCommitsPreserved)
	return result, nil
}

// pushUpdatedBranch pushes the updated branch under the lease. A stale
// lease with a retry still available reports retry=true so the caller
// re-runs the update against the racing run's tip (exactly once).
func (e *gitEnv) pushUpdatedBranch(ctx context.Context, branch, remoteSHA string, retried bool) (bool, error) {
	if err := e.pushBranch(ctx, branch, remoteSHA); err != nil {
		if !retried && isStalePush(err) {
			scopeLogger.Warn("distill rolling pr: stale lease on push, retrying as update", "branch", branch)
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// conflictPath handles a rebase conflict (contracts/rolling-pr.md step
// 4; FR-015): collect the conflicted files, abort the rebase to restore
// the branch to its remote state, label the PR needs-human-resolution,
// and edit the body to list the conflict files. Nothing is pushed — the
// remote branch keeps every human commit exactly as it was.
func (e *gitEnv) conflictPath(ctx context.Context, theme Theme, branch string, pr OpenDistillPR, input RollingPRInput, plan themeWritePlan, stderr, remoteSHA string) (RollingPRResult, error) {
	filesOut, _, code, err := e.runGitCode(ctx, "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return RollingPRResult{}, err
	}
	var conflictFiles []string
	for _, f := range strings.Split(strings.TrimSpace(filesOut), "\n") {
		if f != "" {
			conflictFiles = append(conflictFiles, f)
		}
	}
	if code != 0 && len(conflictFiles) == 0 {
		return RollingPRResult{}, fmt.Errorf("distill rolling pr: rebase conflicted but conflict files could not be listed (exit %d)", code)
	}
	// Abort restores the branch to its pre-rebase state; the remote was
	// never touched, so every human commit survives verbatim.
	if _, err := e.runGit(ctx, "rebase", "--abort"); err != nil {
		return RollingPRResult{}, fmt.Errorf("distill rolling pr: abort conflicted rebase: %w", err)
	}
	scopeLogger.Warn("distill rolling pr: rebase conflict; labeled needs-human-resolution, remote branch untouched",
		"branch", branch, "files", conflictFiles, "rebase_stderr", strings.TrimSpace(stderr))

	article := ReviewQueueArticle{
		Title:         theme.Name,
		Path:          themeArticlePath(theme),
		WhatChanged:   "rebase onto the new base conflicted; the branch was left at its previous state for manual resolution",
		NewlyCited:    theme.Members,
		Supersessions: renderSupersessionPairs(theme.Supersessions),
		Lint:          input.Lint[theme.Name],
		ConfidenceAvg: themeConfidenceAvg(theme.Decisions),
		Decisions:     theme.Decisions,
		ConflictFiles: conflictFiles,
		SkippedFiles:  sortedBoolKeys(plan.skipped),
	}
	labels, err := e.editPRBody(ctx, pr.Number, article, true)
	if err != nil {
		return RollingPRResult{}, err
	}
	return RollingPRResult{
		Theme:                 theme.Name,
		Branch:                branch,
		PRNumber:              pr.Number,
		State:                 RollingPRConflict,
		Labels:                labels,
		HeadSHA:               remoteSHA,
		HumanCommitsPreserved: true,
		ConflictFiles:         conflictFiles,
		SkippedFiles:          sortedBoolKeys(plan.skipped),
		TierWritten:           DistillTierDraft,
	}, nil
}

// themeWritePlan is the pre-checkout analysis of one theme's update:
// which paths the regeneration guard protects, whether anything the run
// writes would differ from the branch's current content, and what the
// branch's article already cites (the body's newly-cited baseline).
type themeWritePlan struct {
	// skipped maps vault-relative path → true where a human commit last
	// touched the path on the PR branch (FR-015 regeneration guard: the
	// run refuses to overwrite human work).
	skipped map[string]bool
	// hasChanges reports whether the article render or any pending
	// hygiene edit differs from the branch's current content. False
	// means the PR is left untouched (SC-004).
	hasChanges bool
	// existingCited lists the sources the branch's article already
	// cites; members beyond these are the run's newly cited learnings.
	existingCited []string
}

// planThemeWrites runs the update path's pre-checkout analysis against
// the remote-tracking ref: the regeneration guard (last author per
// path), the emptiness check (would-write content vs branch content),
// and the existing-citations read. Read-only — nothing is checked out
// and nothing is written.
func (e *gitEnv) planThemeWrites(ctx context.Context, theme Theme, input RollingPRInput, tracking string) (themeWritePlan, error) {
	plan := themeWritePlan{skipped: make(map[string]bool)}
	articlePath := themeArticlePath(theme)

	type hygieneTarget struct{ target, successor string }
	var hygiene []hygieneTarget
	for _, link := range theme.Supersessions {
		if themeHasMember(theme, link.Target) {
			hygiene = append(hygiene, hygieneTarget{target: link.Target, successor: link.Successor})
		}
	}
	sort.Slice(hygiene, func(i, j int) bool {
		if hygiene[i].target != hygiene[j].target {
			return hygiene[i].target < hygiene[j].target
		}
		return hygiene[i].successor < hygiene[j].successor
	})

	probe := func(path string) {
		// A path no commit ever touched is new to this branch — no
		// human edit possible. A path whose last author is not the
		// distiller carries human work the run must not overwrite.
		if author := e.lastAuthorAtPath(ctx, tracking, path); author != "" && author != e.name {
			plan.skipped[path] = true
		}
	}
	probe(articlePath)
	hygienePaths := make(map[string]string, len(hygiene)) // path → successor
	for _, h := range hygiene {
		path := distillLearningsPrefix + h.target + ".md"
		hygienePaths[path] = h.successor
		probe(path)
	}

	currentArticle := e.gitShow(ctx, tracking, articlePath)
	// SC-004 is scope-based (#328): the article changes exactly when the
	// theme has a new member, not cited by the branch's article, that
	// passes the sanitization gate. Deciding this needs no synthesis, so
	// a run with nothing new never calls the synthesizer.
	sel, err := selectFreshLearnings(currentArticle, theme, input.Texts, e.maxNew)
	if err != nil {
		return plan, err
	}
	plan.existingCited = sel.baseCited
	plan.hasChanges = len(sel.fresh) > 0
	for path, successor := range hygienePaths {
		if plan.skipped[path] {
			continue
		}
		if _, changed := RenderSupersededLearning(e.gitShow(ctx, tracking, path), successor); changed {
			plan.hasChanges = true
		}
	}
	return plan, nil
}

// themeArticleBase reads the theme's article as checked out (the base's
// on the create path, the branch's on the update path) and resolves the
// cited sources to keep: an article not yet written is an empty base,
// and a nil existingCited derives from the base article.
func (e *gitEnv) themeArticleBase(articlePath string, existingCited []string) (string, []string, error) {
	base := ""
	cleaned := filepath.Clean(articlePath)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) || filepath.IsAbs(cleaned) {
		return "", nil, fmt.Errorf("distill rolling pr: read path escapes vault root: %s", articlePath)
	}
	if raw, err := os.ReadFile(filepath.Join(e.dir, cleaned)); err == nil {
		base = string(raw)
	} else if !os.IsNotExist(err) {
		return "", nil, fmt.Errorf("distill rolling pr: read %s: %w", articlePath, err)
	}
	if existingCited == nil {
		existingCited = parseArticleSources(base)
	}
	return base, existingCited, nil
}

// writeThemeFiles synthesizes the theme's draft article (#328) and
// writes it plus pending learning hygiene into the working tree (the
// caller has the theme branch checked out), skipping paths the
// regeneration guard protects, and returns the written paths plus the
// theme's review-queue article section. Synthesis runs before anything
// is written, so a themeSynthesisError leaves the tree untouched.
func (e *gitEnv) writeThemeFiles(ctx context.Context, theme Theme, input RollingPRInput, skip map[string]bool, existingCited []string) ([]string, ReviewQueueArticle, error) {
	articlePath := themeArticlePath(theme)
	// The article as checked out (the base's on the create path, the
	// branch's on the update path): synthesis revises it.
	base, existingCited, err := e.themeArticleBase(articlePath, existingCited)
	if err != nil {
		return nil, ReviewQueueArticle{}, err
	}
	var composed composedArticle
	if skip[articlePath] {
		// A human edit owns the article: no synthesis, no write. The
		// skip surfaces in the PR body.
		sel, err := selectFreshLearnings(base, theme, input.Texts, e.maxNew)
		if err != nil {
			return nil, ReviewQueueArticle{}, err
		}
		// The learnings this run would have synthesized stay pending, and
		// the body names them: the PR a human is editing is the one
		// where pending work matters most (FR-013).
		pending := make([]string, 0, len(sel.fresh)+len(sel.held))
		for _, l := range sel.fresh {
			pending = append(pending, l.ID)
		}
		composed = composedArticle{Sources: sel.baseCited, Held: append(pending, sel.held...), Dropped: sel.dropped}
	} else {
		composed, err = composeThemeArticle(ctx, e.synth, base, theme, input.Texts, e.maxNew, e.now())
		if err != nil {
			return nil, ReviewQueueArticle{}, err
		}
	}
	var written []string
	if composed.Content != "" {
		if err := writeFileInVault(e.dir, articlePath, composed.Content); err != nil {
			return nil, ReviewQueueArticle{}, err
		}
		written = append(written, articlePath)
	}
	hygieneWritten, err := e.applyLearningHygiene(theme, skip)
	if err != nil {
		return nil, ReviewQueueArticle{}, err
	}
	written = append(written, hygieneWritten...)

	total := len(composed.Sources)
	whatChanged := fmt.Sprintf("new theme synthesized from %d learnings", len(composed.Added))
	if len(existingCited) > 0 {
		whatChanged = fmt.Sprintf("%d learnings synthesized into the article (%d cited total)", len(composed.Added), total)
	}
	if len(composed.Held) > 0 {
		whatChanged += fmt.Sprintf("; %d more held for a later run", len(composed.Held))
	}
	if skip[articlePath] {
		whatChanged = fmt.Sprintf("human edit preserved, not synthesized; %d learnings held for a later run", len(composed.Held))
	}
	article := ReviewQueueArticle{
		Title:          theme.Name,
		Path:           articlePath,
		WhatChanged:    whatChanged,
		NewlyCited:     composed.Added,
		TotalCited:     total,
		Supersessions:  renderSupersessionPairs(theme.Supersessions),
		Lint:           input.Lint[theme.Name],
		ConfidenceAvg:  themeConfidenceAvg(theme.Decisions),
		Decisions:      theme.Decisions,
		Dropped:        composed.Dropped,
		SkippedFiles:   sortedBoolKeys(skip),
		Held:           composed.Held,
		Conflicts:      composed.Conflicts,
		Proposals:      renderProposals(composed.Proposals),
		SynthesisModel: composed.Model,
		Rewrite:        rewriteSummary(composed),
		Repaired:       composed.Repaired,
	}
	if composed.Content != "" {
		article.Audit = auditCitations(ctx, e.synth, composed.baseBody, composed.body, e.auditSample,
			theme.Name, e.learningText(composed.sources))
	}
	return written, article, nil
}

// rewriteSummary renders the rewrite size for the PR body (#344), or ""
// for a new article or a theme that was not synthesized.
func rewriteSummary(c composedArticle) string {
	if c.BaseParagraphs == 0 || c.Content == "" {
		return ""
	}
	return fmt.Sprintf("%d of %d existing paragraphs kept word for word; %d new or revised", c.KeptParagraphs, c.BaseParagraphs, c.NewParagraphs)
}

// renderProposals renders supersession proposals as
// "<successor> supersedes <target>: <rationale>" lines for the PR body.
func renderProposals(proposals []SupersessionProposal) []string {
	var out []string
	for _, p := range proposals {
		out = append(out, fmt.Sprintf("%s supersedes %s: %s", p.Successor, p.Target, p.Rationale))
	}
	return out
}

// applyLearningHygiene applies the theme's supersession hygiene to the
// working tree's learning files (FR-012): each in-theme target gains
// validity: superseded and superseded_by markers when it does not
// already carry them — append-only, never edited away. Paths the
// regeneration guard protects are skipped; an unreadable learning file
// skips its edit (the supersession still surfaces in the PR body, and
// the next run retries). Returns the paths written.
func (e *gitEnv) applyLearningHygiene(theme Theme, skip map[string]bool) ([]string, error) {
	var written []string
	for _, link := range theme.Supersessions {
		if !themeHasMember(theme, link.Target) {
			continue
		}
		path := distillLearningsPrefix + link.Target + ".md"
		if skip[path] {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(e.dir, path))
		if err != nil {
			scopeLogger.Warn("distill rolling pr: learning file unreadable, hygiene edit skipped", "path", path)
			continue
		}
		if next, changed := RenderSupersededLearning(string(raw), link.Successor); changed {
			if err := writeFileInVault(e.dir, path, next); err != nil {
				return nil, err
			}
			written = append(written, path)
		}
	}
	return written, nil
}

// commitTheme stages and commits the written paths with the distiller's
// authorship. The boolean reports whether a commit landed: paths whose
// content already matches the index stage nothing, and "nothing to
// commit" is the untouched state, not an error.
func (e *gitEnv) commitTheme(ctx context.Context, theme Theme, written []string) (bool, error) {
	if len(written) == 0 {
		return false, nil
	}
	args := append([]string{"add", "--"}, written...)
	if _, err := e.runGit(ctx, args...); err != nil {
		return false, err
	}
	staged, err := e.runGit(ctx, "diff", "--cached", "--name-only")
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(staged) == "" {
		return false, nil
	}
	author := fmt.Sprintf("%s <%s>", e.name, e.email)
	message := fmt.Sprintf("docs(distill): draft %s (%d learnings)", theme.Name, len(theme.Members))
	if _, err := e.runGit(ctx, "commit", "--author", author, "-m", message); err != nil {
		return false, err
	}
	return true, nil
}

// pushBranch pushes the checked-out branch with a force-with-lease CAS
// against expected — the remote tip the run observed. An empty expected
// means the branch must not already exist (the create race's guard).
// Every push the distiller makes is leased; a bare force is never used
// (agent boundary: "git push --force-with-lease" only).
func (e *gitEnv) pushBranch(ctx context.Context, branch, expected string) error {
	_, stderr, code, err := e.runGitCode(ctx, "push", "--force-with-lease="+branch+":"+expected, e.remote, branch)
	if err != nil {
		return err
	}
	if code != 0 {
		return &pushError{stderr: stderr, code: code}
	}
	return nil
}

// remoteBranchSHA returns the remote branch's current tip, or "" when
// the branch does not exist on the remote.
func (e *gitEnv) remoteBranchSHA(ctx context.Context, branch string) (string, error) {
	stdout, _, code, err := e.runGitCode(ctx, "ls-remote", e.remote, "refs/heads/"+branch)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", nil
	}
	fields := strings.Fields(stdout)
	if len(fields) == 0 {
		return "", nil
	}
	return fields[0], nil
}

// gitShow reads a path's content at ref; absent or unreadable paths
// return "" (the caller treats that as "not present on the branch").
func (e *gitEnv) gitShow(ctx context.Context, ref, path string) string {
	stdout, _, code, err := e.runGitCode(ctx, "show", ref+":"+path)
	if err != nil || code != 0 {
		return ""
	}
	return stdout
}

// lastAuthorAtPath returns the author name of the last commit that
// touched path at ref; "" when no commit ever touched it.
func (e *gitEnv) lastAuthorAtPath(ctx context.Context, ref, path string) string {
	stdout, _, code, err := e.runGitCode(ctx, "log", "-1", "--format=%an", ref, "--", path)
	if err != nil || code != 0 {
		return ""
	}
	return strings.TrimSpace(stdout)
}

// humanCommitSubjects lists the commit subjects at ref whose author is
// not the distiller — the human work the rebase must preserve (D-005:
// human commits detected via git log author not Dewey Distiller).
func (e *gitEnv) humanCommitSubjects(ctx context.Context, ref string) ([]string, error) {
	stdout, err := e.runGit(ctx, "log", ref, "--format=%an\x1f%s")
	if err != nil {
		return nil, err
	}
	var subjects []string
	for _, line := range strings.Split(strings.TrimRight(stdout, "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x1f", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == e.name {
			continue
		}
		subjects = append(subjects, parts[1])
	}
	return subjects, nil
}

// subjectsPreserved reports whether every before-subject survives in
// after (with multiplicity) — the SC-006 rebase invariant.
func subjectsPreserved(before, after []string) bool {
	counts := make(map[string]int, len(after))
	for _, s := range after {
		counts[s]++
	}
	for _, s := range before {
		if counts[s] == 0 {
			return false
		}
		counts[s]--
	}
	return true
}

// runGh runs one gh invocation, translating a non-zero exit into a
// *ghError the caller can classify (racing creates, missing labels).
func (e *gitEnv) runGh(ctx context.Context, operation string, args ...string) (string, error) {
	stdout, stderr, code, err := e.gh.Run(ctx, e.dir, args)
	if err != nil {
		return "", fmt.Errorf("distill rolling pr: gh %s: %w", operation, err)
	}
	if code != 0 {
		return "", &ghError{operation: operation, stderr: strings.TrimSpace(stderr), code: code}
	}
	return stdout, nil
}

// createPR opens the theme's pull request with the review-queue body
// and the human-gate + dewey-distill labels, returning the PR number.
func (e *gitEnv) createPR(ctx context.Context, theme Theme, branch string, article ReviewQueueArticle) (int, error) {
	bodyPath, err := writeBodyFile(RenderReviewQueueBodyFor([]ReviewQueueArticle{article}, e.merge))
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.Remove(bodyPath) }()
	labels := e.createLabels(article.Audit)
	if err := e.ensureLabels(ctx, labels...); err != nil {
		return 0, err
	}
	args := []string{
		"pr", "create",
		"--title", distillPRTitle(theme.Name),
		"--body-file", bodyPath,
	}
	for _, l := range labels {
		args = append(args, "--label", l)
	}
	if e.baseBranch != "" && e.baseBranch != "HEAD" {
		args = append(args, "--base", e.baseBranch)
	}
	// The branch was pushed by explicit refspec with no upstream, so gh
	// cannot infer the head; name it. Owner-qualified, it also resolves
	// when the push remote is a fork of the PR's repository (#295).
	head := branch
	if owner := e.remoteOwner(ctx); owner != "" {
		head = owner + ":" + branch
	}
	args = append(args, "--head", head)
	stdout, err := e.runGh(ctx, "pr create", args...)
	if err != nil {
		return 0, err
	}
	return parsePRNumber(stdout)
}

// editPRBody replaces the PR's body with the rendered review queue and
// brings its labels in line with the run (#357): human-gate on or off by
// merge mode, hold on when the citation audit holds and off when a
// passing audit replaces the audit's own hold, and needs-human-resolution
// added when needsHuman is set. It returns the PR's labels afterward.
func (e *gitEnv) editPRBody(ctx context.Context, number int, article ReviewQueueArticle, needsHuman bool) ([]string, error) {
	current, err := e.prLabelsAndBody(ctx, number)
	if err != nil {
		return nil, err
	}
	add, remove := e.labelChanges(current, article.Audit, needsHuman)
	bodyPath, err := writeBodyFile(RenderReviewQueueBodyFor([]ReviewQueueArticle{article}, e.merge))
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(bodyPath) }()
	if err := e.ensureLabels(ctx, add...); err != nil {
		return nil, err
	}
	args := []string{"pr", "edit", strconv.Itoa(number), "--body-file", bodyPath}
	for _, l := range add {
		args = append(args, "--add-label", l)
	}
	for _, l := range remove {
		args = append(args, "--remove-label", l)
	}
	if _, err := e.runGh(ctx, "pr edit", args...); err != nil {
		return nil, err
	}
	return applyLabelChanges(current.labels, add, remove), nil
}

// gateLabels are a PR's mode-canonical labels: dewey-distill always,
// human-gate only in human merge mode (#357). createLabels and the
// untouched result share them; the untouched path reports them without
// a gh call, so a PR created before a human→auto switch may still
// carry a human-gate the list omits — the next update's label sync
// removes it.
func (e *gitEnv) gateLabels() []string {
	var labels []string
	if e.merge != DistillMergeAuto {
		labels = append(labels, LabelHumanGate)
	}
	return append(labels, LabelDeweyDistill)
}

// createLabels are a new PR's labels: the mode-canonical set plus hold
// when the citation audit holds (#357).
func (e *gitEnv) createLabels(audit *CitationAudit) []string {
	labels := e.gateLabels()
	if audit.Holds() {
		labels = append(labels, LabelHold)
	}
	return labels
}

// prState is what the label sync reads from an open PR.
type prState struct {
	labels []string
	body   string
}

// prLabelsAndBody reads the PR's labels and body.
func (e *gitEnv) prLabelsAndBody(ctx context.Context, number int) (prState, error) {
	out, err := e.runGh(ctx, "pr view", "pr", "view", strconv.Itoa(number), "--json", "labels,body")
	if err != nil {
		return prState{}, err
	}
	var v struct {
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
		Body string `json:"body"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &v); err != nil {
		return prState{}, fmt.Errorf("distill rolling pr: parse gh pr view output: %w", err)
	}
	st := prState{body: v.Body}
	for _, l := range v.Labels {
		st.labels = append(st.labels, l.Name)
	}
	return st, nil
}

// auditHoldMarker marks a PR body whose hold label the audit added, so
// a later passing audit removes only a hold it placed, never a
// person's (#357).
const auditHoldMarker = "<!-- dewey-distill: audit-hold -->"

// labelChanges works out the labels to add and remove on an updated PR.
// A hold a person placed stays: only a hold whose body carries the
// audit's marker is the audit's to lift.
func (e *gitEnv) labelChanges(st prState, audit *CitationAudit, needsHuman bool) (add, remove []string) {
	has := func(l string) bool { return slices.Contains(st.labels, l) }
	add, remove = e.gateChanges(has)
	if !has(LabelDeweyDistill) {
		add = append(add, LabelDeweyDistill)
	}
	if needsHuman && !has(LabelNeedsHumanResolution) {
		add = append(add, LabelNeedsHumanResolution)
	}
	// In auto merge mode a PR that needs a person must not merge
	// meanwhile; that hold carries no audit marker, so it is the
	// person's to lift.
	hold := audit.Holds() || needsHuman && e.merge == DistillMergeAuto
	switch {
	case hold && !has(LabelHold):
		add = append(add, LabelHold)
	case !hold && audit != nil && has(LabelHold) && strings.Contains(st.body, auditHoldMarker):
		remove = append(remove, LabelHold)
	}
	return add, remove
}

// gateChanges puts human-gate on in human merge mode and takes it off in
// auto mode.
func (e *gitEnv) gateChanges(has func(string) bool) (add, remove []string) {
	switch {
	case e.merge == DistillMergeAuto && has(LabelHumanGate):
		return nil, []string{LabelHumanGate}
	case e.merge != DistillMergeAuto && !has(LabelHumanGate):
		return []string{LabelHumanGate}, nil
	}
	return nil, nil
}

// applyLabelChanges returns labels with add appended and remove taken
// out, sorted.
func applyLabelChanges(labels, add, remove []string) []string {
	out := make([]string, 0, len(labels)+len(add))
	for _, l := range labels {
		if !slices.Contains(remove, l) {
			out = append(out, l)
		}
	}
	out = append(out, add...)
	sort.Strings(out)
	return out
}

// learningText looks a learning's text up in the run's sources, then in
// the vault's learnings directory, for the citation audit.
func (e *gitEnv) learningText(sources map[string]string) func(string) (string, bool) {
	return func(id string) (string, bool) {
		if t, ok := sources[id]; ok {
			return t, true
		}
		if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
			return "", false
		}
		data, err := os.ReadFile(filepath.Join(e.dir, deweyWorkspaceDir, "learnings", id+".md"))
		if err != nil {
			return "", false
		}
		return string(data), true
	}
}

// distillLabelMeta describes the labels the run puts on its PRs, for
// creating them where they do not exist yet. A lookup function instead
// of a package-level map keeps the label table immutable (CS-007).
func distillLabelMeta(label string) ([2]string, bool) {
	switch label {
	case LabelHumanGate:
		return [2]string{"b60205", "Hands-off for tooling: a human reviews and merges"}, true
	case LabelDeweyDistill:
		return [2]string{"5319e7", "Dewey distill: rolling draft compilation PR"}, true
	case LabelNeedsHumanResolution:
		return [2]string{"d93f0b", "Dewey distill: a rebase or regeneration needs a human"}, true
	case LabelHold:
		return [2]string{"fbca04", "Hold: tooling must not merge this PR"}, true
	}
	return [2]string{}, false
}

// ensureLabels makes sure the PR's repository has each label before a
// PR is created or labeled with it: gh pr create fails outright on an
// unknown label (#295). A label that already exists is fine; any other
// failure is returned. Each label is checked once per run.
func (e *gitEnv) ensureLabels(ctx context.Context, labels ...string) error {
	if e.labelsEnsured == nil {
		e.labelsEnsured = make(map[string]bool)
	}
	for _, label := range labels {
		if e.labelsEnsured[label] {
			continue
		}
		meta, ok := distillLabelMeta(label)
		if !ok {
			return fmt.Errorf("distill rolling pr: unknown distill label %s", label)
		}
		_, stderr, code, err := e.gh.Run(ctx, e.dir, []string{"label", "create", label, "--color", meta[0], "--description", meta[1]})
		if err != nil {
			return fmt.Errorf("distill rolling pr: gh label create %s: %w", label, err)
		}
		if code != 0 && !strings.Contains(strings.ToLower(stderr), "already exists") {
			return &ghError{operation: "label create " + label, stderr: strings.TrimSpace(stderr), code: code}
		}
		e.labelsEnsured[label] = true
	}
	return nil
}

// remoteOwner returns the GitHub owner of the push remote's URL
// (git@host:owner/repo.git, ssh://git@host/owner/repo, or
// https://host/owner/repo), resolved once per run; "" when it cannot be
// read.
func (e *gitEnv) remoteOwner(ctx context.Context) string {
	if e.headOwner != nil {
		return *e.headOwner
	}
	owner := ""
	if out, err := e.runGit(ctx, "remote", "get-url", e.remote); err == nil {
		owner = ownerFromRemoteURL(strings.TrimSpace(out))
	}
	e.headOwner = &owner
	return owner
}

// ownerFromRemoteURL extracts the owner segment from a git remote URL;
// "" for local paths and anything without owner/repo.
func ownerFromRemoteURL(u string) string {
	var path string
	switch {
	case strings.HasPrefix(u, "file://"):
		// A file:// remote is a local transport, never an owner/repo pair.
		return ""
	case strings.Contains(u, "://"):
		rest := u[strings.Index(u, "://")+3:]
		i := strings.IndexByte(rest, '/')
		if i < 0 {
			return ""
		}
		path = rest[i+1:]
	case strings.Contains(u, ":") && !strings.HasPrefix(u, "/"):
		path = u[strings.Index(u, ":")+1:]
	default:
		return ""
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0]
}

// writeBodyFile writes a PR body to a private temp file (gh reads bodies
// from files, keeping multi-kilobyte bodies out of argv).
func writeBodyFile(body string) (string, error) {
	f, err := os.CreateTemp("", "dewey-distill-body-*.md")
	if err != nil {
		return "", fmt.Errorf("distill rolling pr: body temp file: %w", err)
	}
	if _, err := f.WriteString(body); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("distill rolling pr: write body temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("distill rolling pr: close body temp file: %w", err)
	}
	return f.Name(), nil
}

// parsePRNumber extracts the PR number from gh pr create's output (the
// new PR's URL, e.g. https://github.com/owner/repo/pull/12).
func parsePRNumber(out string) (int, error) {
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) == 0 {
		return 0, fmt.Errorf("distill rolling pr: gh pr create returned no URL")
	}
	number, err := strconv.Atoi(filepath.Base(fields[len(fields)-1]))
	if err != nil {
		return 0, fmt.Errorf("distill rolling pr: parse PR number from %q: %w", out, err)
	}
	return number, nil
}

// pushError carries a non-zero git push exit for race classification.
type pushError struct {
	stderr string
	code   int
}

// Error implements error with the push's stderr.
func (p *pushError) Error() string {
	return fmt.Sprintf("distill rolling pr: git push exited %d: %s", p.code, strings.TrimSpace(p.stderr))
}

// isStalePush reports whether a push error is a lease rejection — the
// remote moved between the run's fetch and its push (a racing run landed
// first). Only these retry once as an update.
func isStalePush(err error) bool {
	var p *pushError
	if !errors.As(err, &p) {
		return false
	}
	return strings.Contains(p.stderr, "stale info") || strings.Contains(p.stderr, "rejected")
}

// ghError carries a non-zero gh exit for race classification.
type ghError struct {
	operation string
	stderr    string
	code      int
}

// Error implements error with gh's stderr.
func (g *ghError) Error() string {
	return fmt.Sprintf("distill rolling pr: gh %s exited %d: %s", g.operation, g.code, g.stderr)
}

// isPRAlreadyExists reports whether a gh error is the "a pull request
// already exists for this branch" refusal — a racing run created the PR
// between the run's list and its create.
func isPRAlreadyExists(err error) bool {
	var g *ghError
	if !errors.As(err, &g) {
		return false
	}
	return strings.Contains(g.stderr, "already exists")
}

// themeArticlePath resolves the theme's compiled-article path: the
// existing article the grouping assigned onto, or the theme's own
// compiled/<name>.md for a new theme.
func themeArticlePath(theme Theme) string {
	if theme.ExistingArticle != "" {
		return theme.ExistingArticle
	}
	return distillCompiledPrefix + theme.Name + ".md"
}

// themeHasMember reports whether identity is one of the theme's members.
func themeHasMember(theme Theme, identity string) bool {
	for _, m := range theme.Members {
		if m == identity {
			return true
		}
	}
	return false
}

// sortedBoolKeys lists a bool-map's keys in sorted order.
func sortedBoolKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// themeNames lists the themes' names in order for branch assignment.
func themeNames(themes []Theme) []string {
	names := make([]string, 0, len(themes))
	for _, t := range themes {
		names = append(names, t.Name)
	}
	return names
}

// renderSupersessionPairs renders supersession links as
// "<successor> supersedes <target>" strings for the review queue body.
func renderSupersessionPairs(links []SupersessionLink) []string {
	out := make([]string, 0, len(links))
	for _, l := range links {
		out = append(out, l.Successor+" supersedes "+l.Target)
	}
	return out
}

// themeConfidenceAvg computes the mean decision confidence; zero when
// the theme carries no decisions.
func themeConfidenceAvg(decisions []AssignmentDecision) float64 {
	if len(decisions) == 0 {
		return 0
	}
	sum := 0.0
	for _, d := range decisions {
		sum += d.Confidence
	}
	return sum / float64(len(decisions))
}

// splitFrontmatter splits a markdown document into its YAML frontmatter
// (without the fences) and its body, reporting false when the document
// has no terminated frontmatter.
func splitFrontmatter(content string) (front, body string, ok bool) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return "", content, false
	}
	end := strings.Index(content[4:], "\n---")
	if end < 0 {
		return "", content, false
	}
	front = content[4 : 4+end]
	rest := content[4+end+4:]
	if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[nl+1:]
	} else {
		rest = ""
	}
	return front, strings.TrimLeft(rest, "\n"), true
}

// setFrontmatterLine replaces a top-level key — its line and any
// indented or block-sequence lines under it — with replacement, or
// appends replacement when the key is absent.
func setFrontmatterLine(front, key, replacement string) string {
	lines := strings.Split(front, "\n")
	prefix := key + ":"
	for i, l := range lines {
		if !strings.HasPrefix(l, prefix) {
			continue
		}
		j := i + 1
		for j < len(lines) && (strings.HasPrefix(lines[j], " ") || strings.HasPrefix(lines[j], "\t") || strings.HasPrefix(lines[j], "-")) {
			j++
		}
		out := append(append(append([]string(nil), lines[:i]...), replacement), lines[j:]...)
		return strings.Join(out, "\n")
	}
	return strings.TrimRight(front, "\n") + "\n" + replacement
}

// renderSourcesBlock renders a sources list as a YAML block sequence.
func renderSourcesBlock(sources []string) string {
	var sb strings.Builder
	sb.WriteString("sources:")
	for _, id := range sources {
		sb.WriteString("\n  - ")
		sb.WriteString(id)
	}
	return sb.String()
}

// RenderSupersededLearning applies learning hygiene to one learning
// file's content (FR-012): the superseded target gains
// validity: "superseded" and superseded_by: "<successor>" frontmatter
// markers through the #146 setFrontmatterKeys writer. The edit is
// idempotent for a matching pair and append-only against recorded
// state: a file that already records a different successor is returned
// unchanged (changed=false) — a recorded supersession outranks the
// run's grouping claim, and the pair still surfaces in the PR body for
// human review.
func RenderSupersededLearning(content, successor string) (string, bool) {
	recorded, found := frontmatterScalar(content, "superseded_by")
	if found && recorded != "" && recorded != successor {
		return content, false
	}
	updated, err := setFrontmatterKeys(content, [][2]string{
		{"validity", "superseded"},
		{"superseded_by", successor},
	})
	if err != nil {
		// No frontmatter (or unterminated) — hygiene does not apply.
		return content, false
	}
	return updated, updated != content
}

// Review-queue body bounds (contracts/rolling-pr.md Review Queue Body:
// the assembled body caps at 65k chars; identity lists truncate at
// 100 items).
const (
	maxReviewQueueBodyChars   = 65 * 1024
	maxReviewQueueListItems   = 100
	reviewQueueTruncationNote = "\n\n(body truncated at the 65k character cap)\n"
)

// RenderReviewQueueBody renders a rolling PR's review-queue body
// (contracts/rolling-pr.md Review Queue Body): the human-gate preamble
// followed by one section per article — the escaped What changed,
// Newly cited, Supersessions, Lint, and Confidence lines from
// data-model.md's ReviewQueue — plus the sanitization-drop,
// regeneration-guard-skip, and conflict notes. Every interpolated field
// is escaped per the sanitization gate; identity lists truncate at 100
// items with a pointer to the article file; the assembled body caps at
// 65k characters without splitting a multi-byte rune.
func RenderReviewQueueBody(articles []ReviewQueueArticle) string {
	return RenderReviewQueueBodyFor(articles, DistillMergeHuman)
}

// RenderReviewQueueBodyFor renders the review-queue body for a merge
// mode (#357): the human preamble asks a person to review and merge; the
// auto preamble says tooling merges the PR once its citation audit
// passes, and that a merge does not vouch for the article.
func RenderReviewQueueBodyFor(articles []ReviewQueueArticle, merge string) string {
	var sb strings.Builder
	if merge == DistillMergeAuto {
		sb.WriteString("This pull request was opened by the unattended dewey-distill run in auto merge mode (`distill.merge: auto`). Tooling merges it once its citation audit passes; a `hold` label keeps it open. Articles stay `tier: draft` when merged: a machine merge does not vouch for them.\n\n")
	} else {
		sb.WriteString("This pull request was opened by the unattended weekly dewey-distill run. It carries the `human-gate` label: review and merge it yourself — nothing merges automatically, and no page here reads `tier: validated` until this merge vouches it.\n\n")
	}
	for _, a := range articles {
		fmt.Fprintf(&sb, "## %s (`%s`)\n", escapeMarkdown(a.Title), escapeMarkdown(a.Path))
		if a.WhatChanged != "" {
			fmt.Fprintf(&sb, "**What changed**: %s\n", escapeMarkdown(a.WhatChanged))
		}
		if a.SynthesisModel != "" {
			fmt.Fprintf(&sb, "**Synthesized by**: `%s`\n", escapeMarkdown(a.SynthesisModel))
		}
		if a.Rewrite != "" {
			fmt.Fprintf(&sb, "**Rewrite**: %s\n", escapeMarkdown(a.Rewrite))
		}
		writeAudit(&sb, a)
		writeRepaired(&sb, a)
		writeConflicts(&sb, a)
		writeNewlyCited(&sb, a)
		writeBacktickedList(&sb, "Held for a later run", a.Held)
		writeBacktickedList(&sb, "Proposed supersessions", a.Proposals)
		writeBacktickedList(&sb, "Supersessions", a.Supersessions)
		writeBacktickedList(&sb, "Lint", a.Lint)
		writeConfidence(&sb, a)
		writeDropped(&sb, a)
		for _, f := range a.SkippedFiles {
			fmt.Fprintf(&sb, "regeneration guard: skipped `%s` (human edit preserved)\n", escapeMarkdown(f))
		}
		for _, f := range a.ConflictFiles {
			fmt.Fprintf(&sb, "conflict: `%s` — rebase onto the new base conflicted; the branch was left at its previous state for manual resolution\n", escapeMarkdown(f))
		}
		sb.WriteString("\n")
	}
	return capReviewQueueBody(sb.String())
}

// writeConflicts renders the synthesized article's Open Conflicts lines
// first, so the reviewer starts with what the synthesis could not
// resolve; truncated at 100 lines.
func writeConflicts(sb *strings.Builder, a ReviewQueueArticle) {
	if len(a.Conflicts) == 0 {
		return
	}
	sb.WriteString("**Open conflicts** (review these first):\n")
	shown := a.Conflicts
	if len(shown) > maxReviewQueueListItems {
		shown = shown[:maxReviewQueueListItems]
	}
	for _, line := range shown {
		fmt.Fprintf(sb, "> %s\n", escapeMarkdown(strings.TrimLeft(line, "-* ")))
	}
	if len(a.Conflicts) > maxReviewQueueListItems {
		fmt.Fprintf(sb, "> … %d more lines in the article's Open Conflicts section\n", len(a.Conflicts)-maxReviewQueueListItems)
	}
}

// writeAudit renders the citation audit (#357): its counts, every
// verdict other than supported, and, when it holds the PR, why, with the
// marker that lets a later passing audit lift its own hold.
func writeAudit(sb *strings.Builder, a ReviewQueueArticle) {
	if a.Audit == nil {
		return
	}
	model := ""
	if a.Audit.Model != "" {
		model = fmt.Sprintf(" (`%s`)", escapeMarkdown(a.Audit.Model))
	}
	fmt.Fprintf(sb, "**Citation audit**%s: %s\n", model, escapeMarkdown(a.Audit.Summary()))
	for _, f := range a.Audit.Findings {
		fmt.Fprintf(sb, "- %s: \"%s\" [%s]", f.Verdict, escapeMarkdown(f.Sentence), escapeMarkdown(strings.Join(f.IDs, ", ")))
		if f.Why != "" {
			fmt.Fprintf(sb, ": %s", escapeMarkdown(f.Why))
		}
		sb.WriteString("\n")
	}
	if a.Audit.Holds() {
		sb.WriteString("**Held**: the audit found a sentence its citations do not support, or could not run, so this PR carries `hold`. A later run whose audit passes lifts it.\n")
		sb.WriteString(auditHoldMarker + "\n")
	}
}

// writeRepaired lists the verification problems a repair turn fixed
// (#343): the first output failed on these sentences, so they deserve a
// closer read.
func writeRepaired(sb *strings.Builder, a ReviewQueueArticle) {
	if len(a.Repaired) == 0 {
		return
	}
	sb.WriteString("**Repaired after verification** (the first draft failed these checks; read the fixed sentences closely):\n")
	for _, p := range a.Repaired {
		fmt.Fprintf(sb, "- %s\n", escapeMarkdown(p))
	}
}

// writeNewlyCited renders the **Newly cited** line: `learning/<id>`
// items with a count, truncated at 100 items with a pointer to the
// article file (the article cites every kept member).
func writeNewlyCited(sb *strings.Builder, a ReviewQueueArticle) {
	if len(a.NewlyCited) == 0 {
		return
	}
	shown := a.NewlyCited
	if len(shown) > maxReviewQueueListItems {
		shown = shown[:maxReviewQueueListItems]
	}
	items := make([]string, 0, len(shown))
	for _, id := range shown {
		items = append(items, "`learning/"+escapeMarkdown(id)+"`")
	}
	line := fmt.Sprintf("**Newly cited**: %s (%d)", strings.Join(items, ", "), len(a.NewlyCited))
	if len(a.NewlyCited) > maxReviewQueueListItems {
		line += fmt.Sprintf(" — list truncated; the article `%s` cites every kept member", escapeMarkdown(a.Path))
	}
	sb.WriteString(line + "\n")
}

// writeBacktickedList renders one bold-label line of backticked,
// escaped items (Supersessions pairs, Lint kinds), truncated at 100.
func writeBacktickedList(sb *strings.Builder, label string, items []string) {
	if len(items) == 0 {
		return
	}
	shown := items
	truncated := false
	if len(shown) > maxReviewQueueListItems {
		shown = shown[:maxReviewQueueListItems]
		truncated = true
	}
	quoted := make([]string, 0, len(shown))
	for _, item := range shown {
		quoted = append(quoted, "`"+escapeMarkdown(item)+"`")
	}
	line := fmt.Sprintf("**%s**: %s", label, strings.Join(quoted, ", "))
	if truncated {
		line += " — list truncated"
	}
	sb.WriteString(line + "\n")
}

// writeConfidence renders the **Confidence** line: the decisions' mean
// plus per-decision confidence and source, truncated at 100 decisions.
func writeConfidence(sb *strings.Builder, a ReviewQueueArticle) {
	if len(a.Decisions) == 0 {
		return
	}
	shown := a.Decisions
	truncated := false
	if len(shown) > maxReviewQueueListItems {
		shown = shown[:maxReviewQueueListItems]
		truncated = true
	}
	parts := make([]string, 0, len(shown))
	for _, d := range shown {
		parts = append(parts, fmt.Sprintf("%s: %.2f (%s)", escapeMarkdown(d.Identity), d.Confidence, escapeMarkdown(d.Source)))
	}
	line := fmt.Sprintf("**Confidence**: %.2f avg — %s", a.ConfidenceAvg, strings.Join(parts, ", "))
	if truncated {
		line += " — list truncated"
	}
	sb.WriteString(line + "\n")
}

// writeDropped renders the sanitization-drop notes (FR-013:
// "sanitization: dropped <id> (critical)"), truncated at 100.
func writeDropped(sb *strings.Builder, a ReviewQueueArticle) {
	if len(a.Dropped) == 0 {
		return
	}
	shown := a.Dropped
	if len(shown) > maxReviewQueueListItems {
		shown = shown[:maxReviewQueueListItems]
	}
	for _, id := range shown {
		fmt.Fprintf(sb, "sanitization: dropped `%s` (critical)\n", escapeMarkdown(id))
	}
	if len(a.Dropped) > maxReviewQueueListItems {
		fmt.Fprintf(sb, "sanitization: %d more drops truncated — the run log lists every dropped member\n", len(a.Dropped)-maxReviewQueueListItems)
	}
}

// capReviewQueueBody truncates the assembled body at the 65k character
// cap without splitting a multi-byte rune, appending the truncation
// note when it fires.
func capReviewQueueBody(body string) string {
	if len(body) <= maxReviewQueueBodyChars {
		return body
	}
	cut := body[:maxReviewQueueBodyChars-len(reviewQueueTruncationNote)]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut + reviewQueueTruncationNote
}

// markdownEscaper escapes every Markdown-significant character the
// sanitization gate names, so learning-derived strings interpolated
// into a PR body cannot restructure it.
var markdownEscaper = strings.NewReplacer(
	"[", "\\[",
	"]", "\\]",
	"(", "\\(",
	")", "\\)",
	"!", "\\!",
	"#", "\\#",
	"*", "\\*",
	"_", "\\_",
	"`", "\\`",
	"<", "\\<",
	">", "\\>",
)

// escapeMarkdown escapes [ ] ( ) ! # * _ ` < > in s per the
// sanitization gate's interpolation rule.
func escapeMarkdown(s string) string {
	return markdownEscaper.Replace(s)
}

var (
	// htmlCommentPattern matches HTML comment blocks (possibly
	// multi-line) for the synthesis-content scrub.
	htmlCommentPattern = regexp.MustCompile(`(?s)<!--.*?-->`)
	// dataURIPattern matches data: URIs embedded in text.
	dataURIPattern = regexp.MustCompile(`data:[^\s)>"']*`)
)

// stripUnsafeLearningContent removes HTML comment blocks and data:
// URIs from learning content entering a compiled article — the
// contract's synthesis-content rule: the compiled article is the
// synthesis output, so it omits exactly what a synthesis prompt would.
func stripUnsafeLearningContent(text string) string {
	stripped := htmlCommentPattern.ReplaceAllString(text, "")
	stripped = dataURIPattern.ReplaceAllString(stripped, "")
	return strings.TrimSpace(stripped)
}

// bodyAfterFrontmatter strips a markdown file's YAML frontmatter
// block, returning only the body content (learning files carry their
// information text after the frontmatter). Content without frontmatter
// passes through unchanged; unterminated frontmatter is treated as
// body, mirroring frontmatterBlock's boundary rules.
func bodyAfterFrontmatter(content string) string {
	if !strings.HasPrefix(content, "---") {
		return content
	}
	idx := strings.Index(content[3:], "\n---")
	if idx < 0 {
		return content
	}
	return strings.TrimSpace(strings.TrimLeft(content[3+idx+4:], "\r\n"))
}

// parseArticleSources extracts the sources list from a compiled
// article's YAML frontmatter; absent or unparseable frontmatter and a
// missing sources key all yield nil.
func parseArticleSources(content string) []string {
	block, ok := frontmatterBlock(content)
	if !ok {
		return nil
	}
	var props map[string]any
	if err := yaml.Unmarshal([]byte(block), &props); err != nil {
		return nil
	}
	raw, ok := props["sources"].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		if s, ok := r.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// writeFileInVault writes content to the vault-relative path, creating
// parent directories as needed. The cleaned path must stay under the
// vault root — absolute paths and .. escapes are rejected (SC-004
// traversal guard; defense in depth beneath the branch-slug
// sanitization, which already constrains the article path charset).
func writeFileInVault(dir, rel, content string) error {
	if rel == "" {
		return fmt.Errorf("distill rolling pr: empty write path")
	}
	cleaned := filepath.Clean(rel)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) || filepath.IsAbs(cleaned) {
		return fmt.Errorf("distill rolling pr: write path escapes vault root: %s", rel)
	}
	path := filepath.Join(dir, cleaned)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("distill rolling pr: create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("distill rolling pr: write %s: %w", path, err)
	}
	return nil
}

// distillPRTitle is a distill PR's title: a conventional-commit header,
// because repositories that lint PR titles with commitlint (the
// unbound-force repos do) fail a "dewey-distill: <theme>" title as having
// no type, which blocks the PR's required checks. Only pr create sets
// it, so a title a person edits stays.
func distillPRTitle(theme string) string {
	return "docs(distill): " + theme
}
