package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestDeferSmallThemes pins the deferral rule: only new themes below the
// minimum are held back; themes on an existing article always stay, and
// a minimum of 1 or less defers nothing. Order is preserved.
func TestDeferSmallThemes(t *testing.T) {
	themes := []Theme{
		distillTestTheme("big-new", "", "a", "b", "c"),
		distillTestTheme("small-new", "", "d"),
		distillTestTheme("small-existing", ".uf/dewey/compiled/small-existing.md", "e"),
		distillTestTheme("pair-new", "", "f", "g"),
	}
	names := func(ts []Theme) []string {
		var out []string
		for _, t := range ts {
			out = append(out, t.Name)
		}
		return out
	}
	cases := []struct {
		min          int
		wantKept     []string
		wantDeferred []string
	}{
		{0, []string{"big-new", "small-new", "small-existing", "pair-new"}, nil},
		{1, []string{"big-new", "small-new", "small-existing", "pair-new"}, nil},
		{2, []string{"big-new", "small-existing", "pair-new"}, []string{"small-new"}},
		{3, []string{"big-new", "small-existing"}, []string{"small-new", "pair-new"}},
		{4, []string{"small-existing"}, []string{"big-new", "small-new", "pair-new"}},
	}
	for _, tc := range cases {
		kept, deferred := DeferSmallThemes(themes, tc.min)
		var gotDeferred []string
		for _, d := range deferred {
			gotDeferred = append(gotDeferred, d.Name)
		}
		if !reflect.DeepEqual(names(kept), tc.wantKept) || !reflect.DeepEqual(gotDeferred, tc.wantDeferred) {
			t.Errorf("min %d: kept %v deferred %v, want kept %v deferred %v",
				tc.min, names(kept), gotDeferred, tc.wantKept, tc.wantDeferred)
		}
	}
	_, deferred := DeferSmallThemes(themes, 3)
	if got := deferredMemberCount(deferred); got != 3 {
		t.Errorf("deferred member count = %d, want 3 (d + f,g)", got)
	}
	if got := deferredThemeNames(deferred); !reflect.DeepEqual(got, []string{"pair-new", "small-new"}) {
		t.Errorf("deferred names = %v, want sorted [pair-new small-new]", got)
	}
	if got := deferredThemeNames(nil); got != nil {
		t.Errorf("deferred names of none = %v, want nil", got)
	}
}

// TestResolveDistillGroupingConfig_MinThemeSize pins min_theme_size's
// default, precedence, and validation: a whole number from 1 up, per
// field like the other values, with an invalid vault value warning and
// falling back to the default rather than to the global file.
func TestResolveDistillGroupingConfig_MinThemeSize(t *testing.T) {
	cases := []struct {
		name, vault, global string
		want                int
		wantFrom            string // "vault", "global" or "default"
		wantWarning         string
	}{
		{name: "default", want: 1, wantFrom: "default"},
		{name: "vault", vault: "distill:\n  min_theme_size: 3\n", global: "distill:\n  min_theme_size: 5\n", want: 3, wantFrom: "vault"},
		{name: "global", global: "distill:\n  min_theme_size: 4\n", want: 4, wantFrom: "global"},
		{name: "one is valid", vault: "distill:\n  min_theme_size: 1\n", want: 1, wantFrom: "vault"},
		{name: "zero", vault: "distill:\n  min_theme_size: 0\n", global: "distill:\n  min_theme_size: 5\n", want: 1, wantFrom: "default", wantWarning: "min_theme_size 0 is not a whole number"},
		{name: "negative", vault: "distill:\n  min_theme_size: -2\n", want: 1, wantFrom: "default", wantWarning: "min_theme_size -2"},
		{name: "fraction", vault: "distill:\n  min_theme_size: 2.5\n", want: 1, wantFrom: "default", wantWarning: "min_theme_size 2.5"},
		{name: "too large", vault: "distill:\n  min_theme_size: 1e9\n", want: 1, wantFrom: "default", wantWarning: "from 1 to 10000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			vaultDir := filepath.Join(root, "vault")
			globalDir := filepath.Join(root, "global")
			if tc.vault != "" {
				writeDistillConfig(t, vaultDir, tc.vault)
			}
			if tc.global != "" {
				writeDistillConfig(t, globalDir, tc.global)
			}
			cfg := resolveDistillGroupingConfig(vaultDir, globalDir)
			wantFrom := map[string]string{
				"vault":   filepath.Join(vaultDir, "config.yaml"),
				"global":  filepath.Join(globalDir, "config.yaml"),
				"default": "default",
			}[tc.wantFrom]
			if cfg.MinThemeSize != tc.want || cfg.MinThemeSizeSource != wantFrom {
				t.Errorf("min_theme_size = %d from %q, want %d from %q", cfg.MinThemeSize, cfg.MinThemeSizeSource, tc.want, wantFrom)
			}
			if tc.wantWarning == "" {
				if len(cfg.Warnings) != 0 {
					t.Errorf("warnings = %v, want none", cfg.Warnings)
				}
				return
			}
			if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], tc.wantWarning) {
				t.Errorf("warnings = %v, want one containing %q", cfg.Warnings, tc.wantWarning)
			}
			// The other values still resolve: a bad min_theme_size must not
			// drop the rest of the distill section.
			if cfg.SimilarityThreshold != defaultSimilarityThreshold {
				t.Errorf("threshold = %v, want the default", cfg.SimilarityThreshold)
			}
		})
	}

	// A fractional min_theme_size must not make the YAML decode fail and
	// silently discard the threshold set beside it.
	root := t.TempDir()
	vaultDir := writeDistillConfig(t, filepath.Join(root, "vault"), "distill:\n  similarity_threshold: 0.62\n  min_theme_size: 2.5\n")
	cfg := resolveDistillGroupingConfig(vaultDir, "")
	if cfg.SimilarityThreshold != 0.62 {
		t.Errorf("threshold beside a fractional min_theme_size = %v, want 0.62", cfg.SimilarityThreshold)
	}
}

// setDistillMinThemeSize writes a global config.yaml (under a fresh
// XDG_CONFIG_HOME) setting distill.min_theme_size, so the fixture vault's
// tree stays untouched.
func setDistillMinThemeSize(t *testing.T, n string) {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	writeDistillConfig(t, filepath.Join(xdg, "dewey"), "distill:\n  min_theme_size: "+n+"\n")
}

// TestDistillRun_MinThemeSizeDefersSmallNewThemes: with min_theme_size
// 2, the one-learning db theme is deferred — absent from the themes,
// counted in the summary, recorded in the run file — and rolling_pr opens
// a PR for auth alone, with the deferral on its run artifact.
func TestDistillRun_MinThemeSizeDefersSmallNewThemes(t *testing.T) {
	setDistillMinThemeSize(t, "2")
	vault, ids := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID})
	if err != nil {
		t.Fatalf("GroupLearners returned err %v", err)
	}
	var summary distillGroupSummary
	decodeToolJSON(t, "group_learners", res, &summary)
	if summary.ScopeSize != 3 || summary.Grouped != 2 || summary.DeferredThemes != 1 || summary.DeferredMembers != 1 || summary.MinThemeSize != 2 {
		t.Errorf("summary scope/grouped/deferred themes/deferred members/min = %d/%d/%d/%d/%d, want 3/2/1/1/2",
			summary.ScopeSize, summary.Grouped, summary.DeferredThemes, summary.DeferredMembers, summary.MinThemeSize)
	}
	if len(summary.Themes) != 1 || summary.Themes[0].Name != "auth" {
		t.Errorf("summary themes = %+v, want auth alone", summary.Themes)
	}
	state, err := loadDistillRunState(vault, runID)
	if err != nil {
		t.Fatalf("load run state: %v", err)
	}
	if len(state.Grouping.Deferred) != 1 || state.Grouping.Deferred[0].Name != "db" ||
		!reflect.DeepEqual(state.Grouping.Deferred[0].Members, []string{ids[2]}) {
		t.Errorf("run deferred = %+v, want db with %s", state.Grouping.Deferred, ids[2])
	}

	res, _, err = d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID})
	if err != nil {
		t.Fatalf("RollingPR returned err %v", err)
	}
	var payload distillRollingPRResult
	decodeToolJSON(t, "rolling_pr", res, &payload)
	if len(payload.Results) != 1 || payload.Results[0].Theme != "auth" {
		t.Errorf("rolling_pr results = %+v, want one for auth", payload.Results)
	}
	if payload.DeferredThemes != 1 || payload.NoOpReason != "" {
		t.Errorf("deferred themes/no-op = %d/%q, want 1 and no no-op", payload.DeferredThemes, payload.NoOpReason)
	}
	record := onlyArtifact(t, vault)
	if record.Status != DistillRunComplete || record.ScopeSize != 3 ||
		!reflect.DeepEqual(record.Themes, []string{"auth"}) || !reflect.DeepEqual(record.DeferredThemes, []string{"db"}) {
		t.Errorf("artifact status/scope/themes/deferred = %q/%d/%v/%v, want complete/3/[auth]/[db]",
			record.Status, record.ScopeSize, record.Themes, record.DeferredThemes)
	}

	// The deferred learning stays uncited, so the next run's scope
	// includes it again.
	next, err := loadDistillRunState(vault, scopeRunID(t, d))
	if err != nil {
		t.Fatalf("load next run state: %v", err)
	}
	if !slices.Contains(next.InScope, ids[2]) {
		t.Errorf("next run's in_scope = %v, want it to still include deferred %s", next.InScope, ids[2])
	}
}

// TestDistillGroupLearners_DeprecatedInScopeDefers: the deprecated
// in_scope input applies min_theme_size too — small new themes move from
// themes to deferred, themes plus deferred still partition in_scope, and
// the grouping config reports the value and its source.
func TestDistillGroupLearners_DeprecatedInScopeDefers(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // isolate from the real global config
	dir, _ := initDistillFixtureRepo(t)
	group := func() distillGroupResult {
		t.Helper()
		d := NewDistill(nil, nil, testSynth{}, dir)
		res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{InScope: expectedFixtureInScope()})
		if err != nil {
			t.Fatalf("GroupLearners returned err %v", err)
		}
		var payload distillGroupResult
		decodeToolJSON(t, "group_learners", res, &payload)
		return payload
	}
	// Pick a minimum that splits the fixture's new themes: one more than
	// the smallest new theme's size.
	smallest := 0
	for _, th := range group().Themes {
		if th.ExistingArticle == "" && (smallest == 0 || len(th.Members) < smallest) {
			smallest = len(th.Members)
		}
	}
	if smallest == 0 {
		t.Fatal("fixture grouping has no new theme to defer")
	}
	minSize := smallest + 1
	vaultCfgDir := writeDistillConfig(t, filepath.Join(dir, deweyWorkspaceDir),
		fmt.Sprintf("distill:\n  min_theme_size: %d\n", minSize))

	payload := group()
	if payload.Grouping.MinThemeSize != minSize || payload.Grouping.MinThemeSizeSource != filepath.Join(vaultCfgDir, "config.yaml") {
		t.Errorf("min_theme_size = %d from %q, want %d from the vault config",
			payload.Grouping.MinThemeSize, payload.Grouping.MinThemeSizeSource, minSize)
	}
	if len(payload.Deferred) == 0 {
		t.Fatal("deferred is empty, want the smallest new theme deferred")
	}
	var members []string
	for _, th := range payload.Themes {
		if th.ExistingArticle == "" && len(th.Members) < minSize {
			t.Errorf("theme %s has %d members, below min %d, but was kept", th.Name, len(th.Members), minSize)
		}
		members = append(members, th.Members...)
	}
	for _, d := range payload.Deferred {
		if len(d.Members) >= minSize {
			t.Errorf("deferred %s has %d members, want fewer than %d", d.Name, len(d.Members), minSize)
		}
		members = append(members, d.Members...)
	}
	sort.Strings(members)
	if want := expectedFixtureInScope(); !reflect.DeepEqual(members, want) {
		t.Errorf("themes plus deferred members = %v, want in_scope %v", members, want)
	}
}

// TestDistillRun_EveryThemeDeferredIsNoOp: when min_theme_size defers
// every theme, rolling_pr opens nothing and records a no-op artifact
// naming the deferred themes (a dry run records nothing), instead of
// failing for want of themes.
func TestDistillRun_EveryThemeDeferredIsNoOp(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		name := "real"
		if dryRun {
			name = "dry run"
		}
		t.Run(name, func(t *testing.T) {
			setDistillMinThemeSize(t, "3")
			vault, _ := distillRunFixture(t)
			d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
			runID := scopeRunID(t, d)
			if _, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID}); err != nil {
				t.Fatalf("GroupLearners returned err %v", err)
			}

			res, _, err := d.RollingPR(context.Background(), nil, DistillRollingPRInput{RunID: runID, DryRun: dryRun})
			if err != nil {
				t.Fatalf("RollingPR returned err %v", err)
			}
			if res.IsError {
				t.Fatalf("rolling_pr error = %q, want a no-op result", toolErrorText(t, "rolling_pr", res))
			}
			var payload distillRollingPRResult
			decodeToolJSON(t, "rolling_pr", res, &payload)
			if len(payload.Results) != 0 || payload.NoOpReason != NoOpReasonAllThemesDeferred || payload.DeferredThemes != 2 {
				t.Errorf("results/no-op/deferred = %d/%q/%d, want 0/%q/2",
					len(payload.Results), payload.NoOpReason, payload.DeferredThemes, NoOpReasonAllThemesDeferred)
			}
			if dryRun {
				if payload.Artifact != "" {
					t.Errorf("dry-run artifact = %q, want none", payload.Artifact)
				}
				if _, err := os.Stat(filepath.Join(vault, distillRunsDir)); !os.IsNotExist(err) {
					t.Errorf("distill-runs exists after a dry run (stat err %v)", err)
				}
				return
			}
			record := onlyArtifact(t, vault)
			if record.NoOpReason != NoOpReasonAllThemesDeferred || record.RunID != runID || record.ScopeSize != 3 ||
				len(record.Themes) != 0 || len(record.PRsTouched) != 0 ||
				!reflect.DeepEqual(record.DeferredThemes, []string{"auth", "db"}) {
				t.Errorf("artifact = %+v, want a no-op for run %s with scope 3 deferring [auth db]", record, runID)
			}
		})
	}
}

// TestRecordDeferredDistillRun_RefusesNone: a deferred no-op needs
// deferred themes; with none it is refused, not recorded.
func TestRecordDeferredDistillRun_RefusesNone(t *testing.T) {
	vault := t.TempDir()
	if _, err := RecordDeferredDistillRun(vault, "", nil); err == nil {
		t.Error("RecordDeferredDistillRun with no deferred themes succeeded, want an error")
	}
	if _, err := os.Stat(filepath.Join(vault, distillRunsDir)); !os.IsNotExist(err) {
		t.Errorf("distill-runs exists after a refused record (stat err %v)", err)
	}
}
