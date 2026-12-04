package tools

// Tests for the distill run hand-off (distill_run.go): scope records a
// run, group_learners and rolling_pr read it by run_id, stale runs are
// refused, and a cancelled rolling_pr still leaves its finished themes
// on record.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// distillRunFixture builds the rolling-PR fixture (a clone with a real
// bare remote, so origin/main resolves and scope takes the git leg)
// with two auth learnings and one db learning.
func distillRunFixture(t *testing.T) (vault string, ids []string) {
	t.Helper()
	ids = []string{
		"auth-20260101T000001-alice",
		"auth-20260101T000002-bob",
		"db-20260101T000003-carol",
	}
	vault = initRollingPRFixture(t, map[string]string{
		ids[0]: rollingFixtureLearning("auth", "Alice's auth learning."),
		ids[1]: rollingFixtureLearning("auth", "Bob's auth learning."),
		ids[2]: rollingFixtureLearning("db", "Carol's db learning."),
	})
	return vault, ids
}

// scopeRunID calls the scope tool and returns its run_id.
func scopeRunID(t *testing.T, d *Distill) string {
	t.Helper()
	res, _, err := d.Scope(context.Background(), nil, DistillScopeInput{})
	if err != nil {
		t.Fatalf("Scope returned err %v", err)
	}
	var payload distillScopeResult
	decodeToolJSON(t, "scope", res, &payload)
	if payload.RunID == "" {
		t.Fatal("scope result has no run_id")
	}
	return payload.RunID
}

// TestDistillRun_RoundTrip drives scope → group_learners → rolling_pr
// by run_id alone: the run file carries the scope and the themes, the
// group_learners result is a summary without member identities, and
// the rolling_pr artifact records the run as complete.
func TestDistillRun_RoundTrip(t *testing.T) {
	vault, ids := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}

	runID := scopeRunID(t, d)
	if !runIDPattern.MatchString(runID) {
		t.Errorf("run_id %q does not match the run_id grammar", runID)
	}
	state, err := loadDistillRunState(vault, runID)
	if err != nil {
		t.Fatalf("load run state: %v", err)
	}
	if !reflect.DeepEqual(state.InScope, ids) {
		t.Errorf("run in_scope = %v, want %v", state.InScope, ids)
	}
	if want := rollingGit(t, vault, "rev-parse", "HEAD"); state.VaultHead != want {
		t.Errorf("run vault_head = %q, want %q", state.VaultHead, want)
	}
	// The state directory ignores itself: recording a run leaves the
	// tree clean, untracked files included.
	if out := rollingGit(t, vault, "status", "--porcelain"); out != "" {
		t.Errorf("git status after scope = %q, want clean (state dir must be ignored)", out)
	}

	res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
	if err != nil {
		t.Fatalf("GroupLearners returned err %v", err)
	}
	text := resultText(res)
	for _, id := range ids {
		if strings.Contains(text, id) {
			t.Errorf("group_learners summary names member %s; members belong in the run file only", id)
		}
	}
	var summary distillGroupSummary
	decodeToolJSON(t, "group_learners", res, &summary)
	if summary.RunID != runID || summary.ScopeSize != 3 || summary.Grouped != 3 {
		t.Errorf("summary run_id/scope_size/grouped = %q/%d/%d, want %q/3/3", summary.RunID, summary.ScopeSize, summary.Grouped, runID)
	}
	if got := summary.DecisionMix[DecisionTagFallback]; got != 3 {
		t.Errorf("decision_mix[%s] = %d, want 3 (nil embedder)", DecisionTagFallback, got)
	}
	members := 0
	for _, ts := range summary.Themes {
		members += ts.Members
	}
	if members != 3 {
		t.Errorf("theme member counts sum to %d, want 3", members)
	}
	state, err = loadDistillRunState(vault, runID)
	if err != nil {
		t.Fatalf("reload run state: %v", err)
	}
	if state.Grouping == nil || !reflect.DeepEqual(themeMemberIdentities(state.Grouping.Themes), ids) {
		t.Fatalf("run grouping = %+v, want themes partitioning %v", state.Grouping, ids)
	}

	res, _, err = d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID})
	if err != nil {
		t.Fatalf("RollingPR returned err %v", err)
	}
	var payload distillRollingPRResult
	decodeToolJSON(t, "rolling_pr", res, &payload)
	if len(payload.Results) != len(state.Grouping.Themes) {
		t.Fatalf("results = %d, want one per theme (%d)", len(payload.Results), len(state.Grouping.Themes))
	}
	record := readRunRecord(t, payload.Artifact)
	if record.Status != DistillRunComplete || record.RunID != runID || record.ScopeSize != 3 {
		t.Errorf("artifact status/run_id/scope_size = %q/%q/%d, want %q/%q/3", record.Status, record.RunID, record.ScopeSize, DistillRunComplete, runID)
	}
	if !reflect.DeepEqual(record.ThemesCompleted, record.Themes) {
		t.Errorf("artifact themes_completed = %v, want every theme %v", record.ThemesCompleted, record.Themes)
	}
	// Schema 3 (#357): the artifact also records the run's merge mode
	// and one citation-audit entry per theme. The fixture configures
	// no distill section, so the mode is the human default; the audit
	// ran per theme (testSynth's echo fails verdict parsing, which
	// still leaves a recorded error entry rather than no entry).
	if record.Schema != distillRunRecordSchema {
		t.Errorf("artifact schema = %d, want %d", record.Schema, distillRunRecordSchema)
	}
	if record.Merge != DistillMergeHuman {
		t.Errorf("artifact merge = %q, want %q (the fixture sets no distill config)", record.Merge, DistillMergeHuman)
	}
	if len(record.Audits) != len(payload.Results) {
		t.Errorf("artifact audits = %d entries, want one per theme (%d)", len(record.Audits), len(payload.Results))
	}
}

// TestDistillRun_RollingPRArtifactRecordsMergeAndAudits pins the
// schema-3 fields (#357) on the handler path that writes them: the run
// artifact records the merge mode the vault's config.yaml selected,
// and each written theme's citation audit lands on the record under
// its theme name — including a judge reply that fails verdict parsing,
// which must be carried as the audit's error, not dropped.
func TestDistillRun_RollingPRArtifactRecordsMergeAndAudits(t *testing.T) {
	vault, _ := distillRunFixture(t)
	// The handler reads the vault's .uf/dewey/config.yaml; commit it
	// so scope's recorded HEAD and rolling_pr's clean-tree gate hold.
	writeFixtureFile(t, vault, ".uf/dewey/config.yaml", "distill:\n  merge: auto\n  audit_sample: 4\n")
	rollingGit(t, vault, "add", ".uf/dewey/config.yaml")
	rollingGit(t, vault, "commit", "-q", "-m", "distill config")

	judge := &auditJudge{reply: `[{"item":1,"verdict":"UNSUPPORTED","why":"no"}]`}
	d := &Distill{synth: judge, vaultPath: vault, ghRunner: newFakeGH(t, 11)}

	runID := scopeRunID(t, d)
	if _, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID}); err != nil {
		t.Fatalf("GroupLearners returned err %v", err)
	}
	res, _, err := d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID})
	if err != nil {
		t.Fatalf("RollingPR returned err %v", err)
	}
	var payload distillRollingPRResult
	decodeToolJSON(t, "rolling_pr", res, &payload)
	if len(payload.Results) == 0 {
		t.Fatal("rolling_pr produced no results")
	}
	record := readRunRecord(t, payload.Artifact)
	if record.Schema != distillRunRecordSchema {
		t.Errorf("artifact schema = %d, want %d", record.Schema, distillRunRecordSchema)
	}
	if record.Merge != DistillMergeAuto {
		t.Errorf("artifact merge = %q, want %q (config.yaml sets auto)", record.Merge, DistillMergeAuto)
	}
	if len(judge.audits) != len(payload.Results) {
		t.Errorf("judge saw %d audit prompts, want one per theme (%d)", len(judge.audits), len(payload.Results))
	}
	for _, r := range payload.Results {
		if r.Audit == nil {
			t.Errorf("theme %s: result carries no audit", r.Theme)
			continue
		}
		got, ok := record.Audits[r.Theme]
		if !ok || got == nil {
			t.Errorf("theme %s: artifact records no audit", r.Theme)
			continue
		}
		if got.Unsupported != r.Audit.Unsupported || got.Error != r.Audit.Error || got.Sampled != r.Audit.Sampled {
			t.Errorf("theme %s: artifact audit = %+v, want the result's %+v", r.Theme, got, r.Audit)
		}
	}
}

// TestDistillRun_StaleHeadRefused: a commit after scope moves HEAD, so
// both later stages refuse the run and point back at the scope tool.
func TestDistillRun_StaleHeadRefused(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	writeFixtureFile(t, vault, "README.md", "moved on\n")
	rollingGit(t, vault, "add", "README.md")
	rollingGit(t, vault, "commit", "-q", "-m", "move HEAD")

	res, _, _ := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
	got := toolErrorText(t, "group_learners", res)
	if !strings.Contains(got, "stale") || !strings.Contains(got, "HEAD moved") || !strings.Contains(got, "scope tool again") {
		t.Errorf("group_learners error = %q, want a stale-HEAD refusal naming the scope tool", got)
	}
	res, _, _ = d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID})
	if got := toolErrorText(t, "rolling_pr", res); !strings.Contains(got, "HEAD moved") {
		t.Errorf("rolling_pr error = %q, want a stale-HEAD refusal", got)
	}
}

// TestDistillRun_StaleScopeRefused: with HEAD unchanged, a distill
// policy that excludes a tag changes the recomputed scope, and the run
// is refused with both sizes named.
func TestDistillRun_StaleScopeRefused(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	writeFixtureFile(t, vault, ".uf/dewey/distill-policy.yaml", "exclude_tags:\n  - db\n")

	res, _, _ := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
	got := toolErrorText(t, "group_learners", res)
	if !strings.Contains(got, "scope changed") || !strings.Contains(got, "3 in scope then, 2 now") {
		t.Errorf("group_learners error = %q, want a scope-changed refusal with sizes", got)
	}
}

// TestDistillRun_BacklogFromReplayed covers the backlog_from leg of
// the staleness check: the run records its bound, and checkRunFresh
// recomputes the scope with that same bound. A fresh bounded run passes
// (an unbounded recompute would see a fourth learning and refuse it),
// a run whose recorded bound is dropped is refused as stale, and a
// policy change inside the bounded scope is still caught.
func TestDistillRun_BacklogFromReplayed(t *testing.T) {
	ids := []string{
		"auth-20260101T000001-alice",
		"auth-20260101T000002-bob",
		"db-20260101T000003-carol",
		"db-20260301T000004-dave",
	}
	vault := initRollingPRFixture(t, map[string]string{
		ids[0]: rollingFixtureLearning("auth", "Alice's auth learning."),
		ids[1]: rollingFixtureLearning("auth", "Bob's auth learning."),
		ids[2]: rollingFixtureLearning("db", "Carol's db learning."),
		ids[3]: rollingFixtureLearning("db", "Dave's later db learning."),
	})
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	ctx := context.Background()

	// The bound keeps the three January learnings and drops Dave's.
	const bound = "2026-01-31"
	res, _, err := d.Scope(ctx, nil, DistillScopeInput{BacklogFrom: bound})
	if err != nil {
		t.Fatalf("Scope returned err %v", err)
	}
	var payload distillScopeResult
	decodeToolJSON(t, "scope", res, &payload)
	if payload.RunID == "" {
		t.Fatal("bounded scope result has no run_id")
	}
	state, err := loadDistillRunState(vault, payload.RunID)
	if err != nil {
		t.Fatalf("load run state: %v", err)
	}
	if state.BacklogFrom != bound {
		t.Errorf("run backlog_from = %q, want %q", state.BacklogFrom, bound)
	}
	if want := ids[:3]; !reflect.DeepEqual(state.InScope, want) {
		t.Fatalf("run in_scope = %v, want %v", state.InScope, want)
	}

	// Fresh: the replayed bound reproduces the recorded scope.
	if err := d.checkRunFresh(ctx, state); err != nil {
		t.Errorf("fresh bounded run refused: %v", err)
	}
	res, _, _ = d.GroupLearners(ctx, nil, DistillGroupInput{RunID: payload.RunID})
	if res == nil {
		t.Fatal("group_learners on a fresh bounded run returned a nil result")
	}
	if res.IsError {
		t.Errorf("group_learners on a fresh bounded run failed: %+v", res.Content)
	}

	// A dropped bound recomputes the unbounded scope and must not match.
	unbounded := state
	unbounded.BacklogFrom = ""
	err = d.checkRunFresh(ctx, unbounded)
	if !errors.Is(err, errStaleRun) || !strings.Contains(err.Error(), "3 in scope then, 4 now") {
		t.Errorf("dropped bound: err = %v, want errStaleRun with \"3 in scope then, 4 now\"", err)
	}

	// A moved scope inside the bound is still refused.
	writeFixtureFile(t, vault, ".uf/dewey/distill-policy.yaml", "exclude_tags:\n  - auth\n")
	res, _, _ = d.GroupLearners(ctx, nil, DistillGroupInput{RunID: payload.RunID})
	if got := toolErrorText(t, "group_learners", res); !strings.Contains(got, "scope changed") || !strings.Contains(got, "3 in scope then, 1 now") {
		t.Errorf("group_learners error = %q, want a scope-changed refusal with \"3 in scope then, 1 now\"", got)
	}
}

// TestDistillRun_CheckRunFreshWrapsSentinel pins errStaleRun on both
// staleness kinds, so callers can tell staleness from other failures.
func TestDistillRun_CheckRunFreshWrapsSentinel(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault}
	runID := scopeRunID(t, d)
	state, err := loadDistillRunState(vault, runID)
	if err != nil {
		t.Fatalf("load run state: %v", err)
	}
	if err := d.checkRunFresh(context.Background(), state); err != nil {
		t.Fatalf("fresh run refused: %v", err)
	}
	moved := state
	moved.VaultHead = "0000000000000000000000000000000000000000"
	if err := d.checkRunFresh(context.Background(), moved); !errors.Is(err, errStaleRun) {
		t.Errorf("moved HEAD: err = %v, want errStaleRun", err)
	}
	changed := state
	changed.ScopeDigest = scopeDigest(nil)
	if err := d.checkRunFresh(context.Background(), changed); !errors.Is(err, errStaleRun) {
		t.Errorf("changed scope: err = %v, want errStaleRun", err)
	}
}

// TestDistillRun_InputErrors pins the caller-error paths: malformed and
// path-escaping run_ids, an unknown run, both old and new inputs at
// once, and rolling_pr before group_learners.
func TestDistillRun_InputErrors(t *testing.T) {
	vault, ids := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	ctx := context.Background()

	cases := []struct {
		name string
		call func() *mcp.CallToolResult
		want string
	}{
		{"traversal run_id", func() *mcp.CallToolResult {
			res, _, _ := d.GroupLearners(ctx, nil, DistillGroupInput{RunID: "../../../etc/passwd"})
			return res
		}, "not a run_id"},
		{"unknown run", func() *mcp.CallToolResult {
			res, _, _ := d.RollingPR(ctx, nil, DistillRollingPRInput{RunID: "20260101T000000-deadbeef"})
			return res
		}, "call the scope tool first"},
		{"group both inputs", func() *mcp.CallToolResult {
			res, _, _ := d.GroupLearners(ctx, nil, DistillGroupInput{RunID: "20260101T000000-deadbeef", InScope: ids})
			return res
		}, "not both"},
		{"rolling both inputs", func() *mcp.CallToolResult {
			res, _, _ := d.RollingPR(ctx, nil, DistillRollingPRInput{RunID: "20260101T000000-deadbeef", Themes: []Theme{{Name: "auth"}}})
			return res
		}, "not both"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := toolErrorText(t, tc.name, tc.call()); !strings.Contains(got, tc.want) {
				t.Errorf("error = %q, want it to contain %q", got, tc.want)
			}
		})
	}

	runID := scopeRunID(t, d)
	res, _, _ := d.RollingPR(ctx, nil, DistillRollingPRInput{RunID: runID})
	if got := toolErrorText(t, "rolling_pr before group", res); !strings.Contains(got, "call group_learners") {
		t.Errorf("rolling_pr before group error = %q, want a pointer to group_learners", got)
	}
}

// TestDistillRun_EmptyScopeRecordsNoRun: the no-op exit records its
// artifact but no run — there is nothing for later stages to read.
func TestDistillRun_EmptyScopeRecordsNoRun(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault}
	// A cutoff before every fixture timestamp empties the scope.
	res, _, err := d.Scope(context.Background(), nil, DistillScopeInput{BacklogFrom: "2025-12-31"})
	if err != nil {
		t.Fatalf("Scope returned err %v", err)
	}
	var payload distillScopeResult
	decodeToolJSON(t, "scope", res, &payload)
	if !payload.NoOp || payload.RunID != "" {
		t.Errorf("no_op/run_id = %v/%q, want true/empty", payload.NoOp, payload.RunID)
	}
	if _, err := os.Stat(filepath.Join(vault, distillStateDir)); !os.IsNotExist(err) {
		t.Errorf("state dir exists after a no-op scope (stat err %v)", err)
	}
}

// cancellingGH wraps fakeGH: the second `gh pr create` cancels the run's
// context and fails the way a killed gh would — the MCP-timeout case.
type cancellingGH struct {
	*fakeGH
	cancel  context.CancelFunc
	creates int
}

func (c *cancellingGH) Run(ctx context.Context, dir string, args []string) (string, string, int, error) {
	if len(args) >= 2 && args[0] == "pr" && args[1] == "create" {
		c.creates++
		if c.creates == 2 {
			c.cancel()
			return "", "", -1, context.Canceled
		}
	}
	return c.fakeGH.Run(ctx, dir, args)
}

// TestDistillRun_CancelledRunRecordsFinishedThemes: a run cancelled
// during its second theme still leaves an artifact that records the
// first theme as completed and its PR branch as touched, with status
// incomplete and the cancellation as the error.
func TestDistillRun_CancelledRunRecordsFinishedThemes(t *testing.T) {
	vault, ids := distillRunFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gh := &cancellingGH{fakeGH: newFakeGH(t, 11), cancel: cancel}
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: gh}

	res, _, err := d.RollingPR(ctx, nil, DistillRollingPRInput{
		Themes: []Theme{
			distillTestTheme("auth", "", ids[0], ids[1]),
			distillTestTheme("db", "", ids[2]),
		},
	})
	if err != nil {
		t.Fatalf("RollingPR returned err %v, want error result", err)
	}
	got := toolErrorText(t, "rolling_pr", res)
	if !strings.Contains(got, "1 theme(s) finished") {
		t.Errorf("rolling_pr error = %q, want the finished-theme count", got)
	}

	entries, err := os.ReadDir(filepath.Join(vault, distillRunsDir))
	if err != nil {
		t.Fatalf("read distill-runs: %v", err)
	}
	var artifacts []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") && !strings.HasPrefix(e.Name(), ".") {
			artifacts = append(artifacts, e.Name())
		}
	}
	if len(artifacts) != 1 {
		t.Fatalf("distill-runs holds %v, want exactly one artifact (no temp files left behind)", entries)
	}
	record := readRunRecord(t, filepath.Join(vault, distillRunsDir, artifacts[0]))
	if record.Status != DistillRunIncomplete {
		t.Errorf("status = %q, want %q", record.Status, DistillRunIncomplete)
	}
	if !reflect.DeepEqual(record.ThemesCompleted, []string{"auth"}) {
		t.Errorf("themes_completed = %v, want [auth]", record.ThemesCompleted)
	}
	authBranch := AssignThemeBranches([]string{"auth", "db"})["auth"]
	if !reflect.DeepEqual(record.PRsTouched, []string{authBranch}) {
		t.Errorf("prs_touched = %v, want [%s]", record.PRsTouched, authBranch)
	}
	if !reflect.DeepEqual(record.Themes, []string{"auth", "db"}) {
		t.Errorf("themes = %v, want [auth db]", record.Themes)
	}
	if record.Error == "" {
		t.Error("error is empty, want the cancellation")
	}
}

// TestManageRollingPRs_CancelledBeforeThemeStops: a context cancelled
// between themes stops the run before the next theme touches anything.
func TestManageRollingPRs_CancelledBeforeThemeStops(t *testing.T) {
	vault, ids := distillRunFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gh := newFakeGH(t, 11)
	var done []string
	_, err := ManageRollingPRs(ctx, RollingPROptions{Synthesizer: testSynth{}, Now: fixedNow, VaultDir: vault, GhRunner: gh}, RollingPRInput{
		Themes: []Theme{
			distillTestTheme("auth", "", ids[0], ids[1]),
			distillTestTheme("db", "", ids[2]),
		},
		Texts: map[string]string{
			ids[0]: rollingFixtureLearning("auth", "Alice's auth learning."),
			ids[1]: rollingFixtureLearning("auth", "Bob's auth learning."),
			ids[2]: rollingFixtureLearning("db", "Carol's db learning."),
		},
		OnThemeDone: func(r RollingPRResult) {
			done = append(done, r.Theme)
			cancel()
		},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if !reflect.DeepEqual(done, []string{"auth"}) {
		t.Errorf("themes done = %v, want [auth]", done)
	}
	creates := 0
	for _, c := range gh.calls {
		if c == "create" {
			creates++
		}
	}
	if creates != 1 {
		t.Errorf("gh pr create calls = %d, want 1 (db must not start)", creates)
	}
}

// readRunRecord decodes the run artifact at path.
func readRunRecord(t *testing.T, path string) DistillRunRecord {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read run artifact %s: %v", path, err)
	}
	var record DistillRunRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decode run artifact: %v\n%s", err, data)
	}
	return record
}

// onlyArtifact returns the single run artifact in the vault's
// distill-runs directory, failing if there is not exactly one or if a
// temp file was left behind.
func onlyArtifact(t *testing.T, vault string) DistillRunRecord {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(vault, distillRunsDir))
	if err != nil {
		t.Fatalf("read distill-runs: %v", err)
	}
	var names []string
	for _, e := range entries {
		if e.Name() == ".gitignore" {
			continue
		}
		names = append(names, e.Name())
	}
	if len(names) != 1 || !strings.HasSuffix(names[0], ".json") {
		t.Fatalf("distill-runs holds %v, want exactly one artifact and no temp files", names)
	}
	return readRunRecord(t, filepath.Join(vault, distillRunsDir, names[0]))
}

// TestDistillRun_CancelledRunIDRunRecordsFinishedThemes: the run_id
// path under cancellation — the artifact records the run_id, the first
// theme as completed, and status incomplete.
func TestDistillRun_CancelledRunIDRunRecordsFinishedThemes(t *testing.T) {
	vault, _ := distillRunFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gh := &cancellingGH{fakeGH: newFakeGH(t, 11), cancel: cancel}
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: gh}

	runID := scopeRunID(t, d)
	if _, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID}); err != nil {
		t.Fatalf("GroupLearners returned err %v", err)
	}
	state, err := loadDistillRunState(vault, runID)
	if err != nil || state.Grouping == nil || len(state.Grouping.Themes) < 2 {
		t.Fatalf("run grouping = %+v (err %v), want at least two themes", state.Grouping, err)
	}

	res, _, err := d.RollingPR(ctx, nil, DistillRollingPRInput{RunID: runID})
	if err != nil {
		t.Fatalf("RollingPR returned err %v, want error result", err)
	}
	if got := toolErrorText(t, "rolling_pr", res); !strings.Contains(got, "1 theme(s) finished") {
		t.Errorf("rolling_pr error = %q, want the finished-theme count", got)
	}
	record := onlyArtifact(t, vault)
	if record.RunID != runID {
		t.Errorf("artifact run_id = %q, want %q", record.RunID, runID)
	}
	if record.Status != DistillRunIncomplete || record.Error == "" {
		t.Errorf("artifact status/error = %q/%q, want %q with the cancellation", record.Status, record.Error, DistillRunIncomplete)
	}
	if len(record.ThemesCompleted) != 1 || record.ThemesCompleted[0] != record.Themes[0] {
		t.Errorf("themes_completed = %v, want the first theme of %v", record.ThemesCompleted, record.Themes)
	}
}

// TestDistillRun_GroupTwiceOverwritesGrouping: a second group_learners
// on the same run replaces the recorded grouping and returns the same
// summary — the run holds one grouping, never two.
func TestDistillRun_GroupTwiceOverwritesGrouping(t *testing.T) {
	vault, ids := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	var summaries [2]distillGroupSummary
	var groupedAt [2]time.Time
	for i := range summaries {
		res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
		if err != nil {
			t.Fatalf("GroupLearners #%d returned err %v", i+1, err)
		}
		decodeToolJSON(t, "group_learners", res, &summaries[i])
		state, err := loadDistillRunState(vault, runID)
		if err != nil || state.Grouping == nil {
			t.Fatalf("run after GroupLearners #%d: grouping %+v, err %v", i+1, state.Grouping, err)
		}
		if !reflect.DeepEqual(themeMemberIdentities(state.Grouping.Themes), ids) {
			t.Errorf("grouping #%d members = %v, want %v", i+1, themeMemberIdentities(state.Grouping.Themes), ids)
		}
		groupedAt[i] = state.Grouping.GroupedAt
	}
	if !reflect.DeepEqual(summaries[0], summaries[1]) {
		t.Errorf("summaries differ across calls: %+v vs %+v", summaries[0], summaries[1])
	}
	if groupedAt[1].Before(groupedAt[0]) {
		t.Errorf("second grouped_at %v precedes first %v, want the second grouping recorded", groupedAt[1], groupedAt[0])
	}
}

// TestDistillRun_DryRunByRunIDRecordsNothing: rolling_pr with run_id and
// dry_run previews every theme, records no artifact, and leaves the run
// file unchanged.
func TestDistillRun_DryRunByRunIDRecordsNothing(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)
	if _, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID}); err != nil {
		t.Fatalf("GroupLearners returned err %v", err)
	}
	statePath := filepath.Join(vault, distillStateDir, runID+".json")
	before, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("read run state: %v", err)
	}

	res, _, err := d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID, DryRun: true})
	if err != nil {
		t.Fatalf("RollingPR returned err %v", err)
	}
	var payload distillRollingPRResult
	decodeToolJSON(t, "rolling_pr", res, &payload)
	state, _ := loadDistillRunState(vault, runID)
	if len(payload.Results) != len(state.Grouping.Themes) {
		t.Errorf("dry-run results = %d, want one per theme (%d)", len(payload.Results), len(state.Grouping.Themes))
	}
	if payload.Artifact != "" {
		t.Errorf("dry-run artifact = %q, want none", payload.Artifact)
	}
	if _, err := os.Stat(filepath.Join(vault, distillRunsDir)); !os.IsNotExist(err) {
		t.Errorf("distill-runs exists after a dry run (stat err %v), want no artifact", err)
	}
	after, err := os.ReadFile(statePath)
	if err != nil || string(after) != string(before) {
		t.Errorf("run state changed by a dry run (err %v)", err)
	}
}

// TestDistillRun_RefusedRunIsRecorded: a run ManageRollingPRs refuses
// before any theme (dirty tracked tree) is on record as incomplete with
// no completed themes and the refusal as its error.
func TestDistillRun_RefusedRunIsRecorded(t *testing.T) {
	vault, ids := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	writeFixtureFile(t, vault, ".uf/dewey/learnings/"+ids[0]+".md", "edited in place\n")

	res, _, err := d.RollingPR(context.Background(), nil, DistillRollingPRInput{
		Themes: []Theme{distillTestTheme("auth", "", ids[0], ids[1]), distillTestTheme("db", "", ids[2])},
	})
	if err != nil {
		t.Fatalf("RollingPR returned err %v, want error result", err)
	}
	if got := toolErrorText(t, "rolling_pr", res); !strings.Contains(got, "uncommitted tracked changes") {
		t.Errorf("rolling_pr error = %q, want the dirty-tree refusal", got)
	}
	record := onlyArtifact(t, vault)
	if record.Status != DistillRunIncomplete || !strings.Contains(record.Error, "uncommitted tracked changes") {
		t.Errorf("status/error = %q/%q, want %q with the refusal", record.Status, record.Error, DistillRunIncomplete)
	}
	if len(record.ThemesCompleted) != 0 || len(record.PRsTouched) != 0 {
		t.Errorf("themes_completed/prs_touched = %v/%v, want both empty", record.ThemesCompleted, record.PRsTouched)
	}
}

// TestDistillRunRecorder_RewriteFailure: a failed per-theme rewrite is
// repaired by a successful finish, and reported by finish when the
// final rewrite fails too.
func TestDistillRunRecorder_RewriteFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not bind root")
	}
	themes := []Theme{distillTestTheme("auth", "", "a"), distillTestTheme("db", "", "b")}

	t.Run("finish repairs", func(t *testing.T) {
		vault := t.TempDir()
		rec := newDistillRunRecorder(vault, "", themes, nil)
		path, err := rec.start()
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		dir := filepath.Dir(path)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		rec.themeDone(RollingPRResult{Theme: "auth", State: RollingPRCreated, Branch: "dewey-distill/auth"})
		if rec.writeErr == nil {
			t.Fatal("themeDone in a read-only dir recorded no write error")
		}
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		if err := rec.finish(nil); err != nil {
			t.Fatalf("finish after the dir is writable again: %v", err)
		}
		record := readRunRecord(t, path)
		if record.Status != DistillRunComplete || !reflect.DeepEqual(record.ThemesCompleted, []string{"auth"}) {
			t.Errorf("repaired artifact status/themes_completed = %q/%v, want %q/[auth]", record.Status, record.ThemesCompleted, DistillRunComplete)
		}
	})

	t.Run("finish reports", func(t *testing.T) {
		vault := t.TempDir()
		rec := newDistillRunRecorder(vault, "", themes, nil)
		path, err := rec.start()
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		dir := filepath.Dir(path)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		rec.themeDone(RollingPRResult{Theme: "auth", State: RollingPRCreated, Branch: "dewey-distill/auth"})
		err = rec.finish(nil)
		if err == nil || !strings.Contains(err.Error(), "earlier:") {
			t.Errorf("finish err = %v, want the final failure plus the earlier one", err)
		}
	})
}

// TestDistillRun_PruneOldStates: recording a run removes state and temp
// files older than the TTL and keeps recent ones and unrelated files.
func TestDistillRun_PruneOldStates(t *testing.T) {
	vault := t.TempDir()
	dir := filepath.Join(vault, distillStateDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	old := now.Add(-distillRunStateTTL - time.Hour)
	files := map[string]time.Time{
		"20260101T000000-0000000a.json": old,
		".distill-123.tmp":              old,
		"20260101T000000-0000000b.json": now,
		"notes.json":                    old,
		".gitignore":                    old,
	}
	for name, mtime := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	if got := pruneDistillRunStates(vault, now); got != 2 {
		t.Errorf("pruned %d files, want 2", got)
	}
	for name, mtime := range files {
		_, err := os.Stat(filepath.Join(dir, name))
		wantGone := mtime.Equal(old) && (strings.HasPrefix(name, "2026") || strings.HasPrefix(name, ".distill-"))
		if gone := os.IsNotExist(err); gone != wantGone {
			t.Errorf("%s removed = %v, want %v", name, gone, wantGone)
		}
	}
}

// TestDistillRun_SymlinkedStateDirRefused: a state directory that is a
// symlink is refused on both save and load.
func TestDistillRun_SymlinkedStateDirRefused(t *testing.T) {
	vault := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(vault, distillStateDir)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(vault, distillStateDir)); err != nil {
		t.Fatal(err)
	}
	state := distillRunState{Schema: distillRunStateSchema, RunID: "20260101T000000-0000000a"}
	if err := saveDistillRunState(vault, state); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("save err = %v, want a symlink refusal", err)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("save wrote %d file(s) through the symlink", len(entries))
	}
	if _, err := loadDistillRunState(vault, state.RunID); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("load err = %v, want a symlink refusal", err)
	}
}
