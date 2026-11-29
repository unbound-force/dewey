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
	d := &Distill{vaultPath: vault, ghRunner: newFakeGH(t, 11)}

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
}

// TestDistillRun_StaleHeadRefused: a commit after scope moves HEAD, so
// both later stages refuse the run and point back at the scope tool.
func TestDistillRun_StaleHeadRefused(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{vaultPath: vault, ghRunner: newFakeGH(t, 11)}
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
	d := &Distill{vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	writeFixtureFile(t, vault, ".uf/dewey/distill-policy.yaml", "exclude_tags:\n  - db\n")

	res, _, _ := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
	got := toolErrorText(t, "group_learners", res)
	if !strings.Contains(got, "scope changed") || !strings.Contains(got, "3 in scope then, 2 now") {
		t.Errorf("group_learners error = %q, want a scope-changed refusal with sizes", got)
	}
}

// TestDistillRun_CheckRunFreshWrapsSentinel pins errStaleRun on both
// staleness kinds, so callers can tell staleness from other failures.
func TestDistillRun_CheckRunFreshWrapsSentinel(t *testing.T) {
	vault, _ := distillRunFixture(t)
	d := &Distill{vaultPath: vault}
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
	d := &Distill{vaultPath: vault, ghRunner: newFakeGH(t, 11)}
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
	d := &Distill{vaultPath: vault}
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
	d := &Distill{vaultPath: vault, ghRunner: gh}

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
	_, err := ManageRollingPRs(ctx, RollingPROptions{VaultDir: vault, GhRunner: gh}, RollingPRInput{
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
