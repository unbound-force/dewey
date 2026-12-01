package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeDistillConfig writes a config.yaml with the given body into dir,
// creating dir, and returns dir.
func writeDistillConfig(t *testing.T, dir, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o644); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}
	return dir
}

// TestResolveDistillGroupingConfig_Defaults: with no config file anywhere,
// both values are the built-in defaults, sourced "default", no warnings.
func TestResolveDistillGroupingConfig_Defaults(t *testing.T) {
	cfg := resolveDistillGroupingConfig(t.TempDir(), "")
	if cfg.SimilarityThreshold != 0.5 || cfg.TieMargin != 0.05 {
		t.Errorf("defaults = (%v, %v), want (0.5, 0.05)", cfg.SimilarityThreshold, cfg.TieMargin)
	}
	if cfg.SimilarityThresholdSource != "default" || cfg.TieMarginSource != "default" {
		t.Errorf("sources = (%q, %q), want both \"default\"", cfg.SimilarityThresholdSource, cfg.TieMarginSource)
	}
	if len(cfg.Warnings) != 0 {
		t.Errorf("warnings = %v, want none", cfg.Warnings)
	}
}

// TestResolveDistillGroupingConfig_Precedence pins the embedding-style
// file precedence (per-vault over global), resolved per field so a vault
// can override one value and inherit the other.
func TestResolveDistillGroupingConfig_Precedence(t *testing.T) {
	cases := []struct {
		name                      string
		vault, global             string
		wantThreshold, wantMargin float64
		wantThresholdFrom         string // "vault", "global" or "default"
		wantMarginFrom            string
	}{
		{
			name:          "vault wins over global",
			vault:         "distill:\n  similarity_threshold: 0.7\n  tie_margin: 0.02\n",
			global:        "distill:\n  similarity_threshold: 0.6\n  tie_margin: 0.03\n",
			wantThreshold: 0.7, wantMargin: 0.02,
			wantThresholdFrom: "vault", wantMarginFrom: "vault",
		},
		{
			name:          "global applies when vault has no distill section",
			vault:         "embedding:\n  model: granite-embedding:30m\n",
			global:        "distill:\n  similarity_threshold: 0.6\n  tie_margin: 0.03\n",
			wantThreshold: 0.6, wantMargin: 0.03,
			wantThresholdFrom: "global", wantMarginFrom: "global",
		},
		{
			name:          "per-field: vault threshold, global margin",
			vault:         "distill:\n  similarity_threshold: 0.75\n",
			global:        "distill:\n  similarity_threshold: 0.6\n  tie_margin: 0.01\n",
			wantThreshold: 0.75, wantMargin: 0.01,
			wantThresholdFrom: "vault", wantMarginFrom: "global",
		},
		{
			name:          "per-field: global threshold, default margin",
			global:        "distill:\n  similarity_threshold: 0.8\n",
			wantThreshold: 0.8, wantMargin: 0.05,
			wantThresholdFrom: "global", wantMarginFrom: "default",
		},
		{
			name:          "unparseable vault file is ignored",
			vault:         "distill: [not: a: map\n",
			global:        "distill:\n  tie_margin: 0.04\n",
			wantThreshold: 0.5, wantMargin: 0.04,
			wantThresholdFrom: "default", wantMarginFrom: "global",
		},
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
			if cfg.SimilarityThreshold != tc.wantThreshold || cfg.TieMargin != tc.wantMargin {
				t.Errorf("values = (%v, %v), want (%v, %v)", cfg.SimilarityThreshold, cfg.TieMargin, tc.wantThreshold, tc.wantMargin)
			}
			from := map[string]string{
				"vault":   filepath.Join(vaultDir, "config.yaml"),
				"global":  filepath.Join(globalDir, "config.yaml"),
				"default": "default",
			}
			if cfg.SimilarityThresholdSource != from[tc.wantThresholdFrom] {
				t.Errorf("threshold source = %q, want %q", cfg.SimilarityThresholdSource, from[tc.wantThresholdFrom])
			}
			if cfg.TieMarginSource != from[tc.wantMarginFrom] {
				t.Errorf("margin source = %q, want %q", cfg.TieMarginSource, from[tc.wantMarginFrom])
			}
			if len(cfg.Warnings) != 0 {
				t.Errorf("warnings = %v, want none", cfg.Warnings)
			}
		})
	}
}

// TestResolveDistillGroupingConfig_ValidationFallback: a value outside its
// range warns and falls back to the default — not to a lower-precedence
// file — while the bounds' valid neighbours (margin 0) are accepted.
func TestResolveDistillGroupingConfig_ValidationFallback(t *testing.T) {
	cases := []struct {
		name                      string
		vault                     string
		wantThreshold, wantMargin float64
		wantWarnings              []string // substrings, one per warning
	}{
		// The global file sets (0.9, 0.2): a field the vault leaves unset
		// inherits it, a field the vault sets invalidly does not.
		{"threshold zero", "distill:\n  similarity_threshold: 0\n", 0.5, 0.2, []string{"similarity_threshold 0 is outside (0,1)"}},
		{"threshold one", "distill:\n  similarity_threshold: 1\n", 0.5, 0.2, []string{"similarity_threshold 1 is outside (0,1)"}},
		{"threshold negative", "distill:\n  similarity_threshold: -0.2\n", 0.5, 0.2, []string{"similarity_threshold -0.2 is outside (0,1)"}},
		{"margin half", "distill:\n  tie_margin: 0.5\n", 0.9, 0.05, []string{"tie_margin 0.5 is outside [0,0.5)"}},
		{"margin negative", "distill:\n  tie_margin: -0.01\n", 0.9, 0.05, []string{"tie_margin -0.01 is outside [0,0.5)"}},
		{"margin zero is valid", "distill:\n  tie_margin: 0\n", 0.9, 0, nil},
		{"both invalid", "distill:\n  similarity_threshold: 2\n  tie_margin: 0.9\n", 0.5, 0.05, []string{"similarity_threshold 2", "tie_margin 0.9"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			vaultDir := writeDistillConfig(t, filepath.Join(root, "vault"), tc.vault)
			// A valid global value must NOT rescue an invalid vault value.
			globalDir := writeDistillConfig(t, filepath.Join(root, "global"), "distill:\n  similarity_threshold: 0.9\n  tie_margin: 0.2\n")
			cfg := resolveDistillGroupingConfig(vaultDir, globalDir)
			if cfg.SimilarityThreshold != tc.wantThreshold || cfg.TieMargin != tc.wantMargin {
				t.Errorf("values = (%v, %v), want (%v, %v)", cfg.SimilarityThreshold, cfg.TieMargin, tc.wantThreshold, tc.wantMargin)
			}
			if len(cfg.Warnings) != len(tc.wantWarnings) {
				t.Fatalf("warnings = %v, want %d", cfg.Warnings, len(tc.wantWarnings))
			}
			for i, want := range tc.wantWarnings {
				if !strings.Contains(cfg.Warnings[i], want) || !strings.Contains(cfg.Warnings[i], vaultDir) {
					t.Errorf("warning[%d] = %q, want it to contain %q and the vault path", i, cfg.Warnings[i], want)
				}
			}
		})
	}
}

// TestReadDistillGroupingConfig_HonorsXDGConfigHome: the exported reader
// finds the global file under $XDG_CONFIG_HOME/dewey, like the embedding
// settings do.
func TestReadDistillGroupingConfig_HonorsXDGConfigHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	writeDistillConfig(t, filepath.Join(xdg, "dewey"), "distill:\n  similarity_threshold: 0.66\n  tie_margin: 0.7\n")

	cfg := ReadDistillGroupingConfig(filepath.Join(t.TempDir(), ".uf", "dewey"))
	if cfg.SimilarityThreshold != 0.66 {
		t.Errorf("threshold = %v, want 0.66 from $XDG_CONFIG_HOME/dewey/config.yaml", cfg.SimilarityThreshold)
	}
	if cfg.TieMargin != 0.05 || len(cfg.Warnings) != 1 {
		t.Errorf("margin = %v warnings = %v, want default 0.05 with one warning", cfg.TieMargin, cfg.Warnings)
	}
}

// TestEffectiveGroupingParams pins GroupOptions' zero/sentinel semantics
// and the apply mapping that lets a configured tie_margin of 0 through.
func TestEffectiveGroupingParams(t *testing.T) {
	cases := []struct {
		name                      string
		cfg                       *DistillGroupingConfig // nil: zero GroupOptions
		wantThreshold, wantMargin float64
	}{
		{"zero options select defaults", nil, 0.5, 0.05},
		{"configured values pass through", &DistillGroupingConfig{SimilarityThreshold: 0.62, TieMargin: 0.02}, 0.62, 0.02},
		{"configured margin zero stays zero", &DistillGroupingConfig{SimilarityThreshold: 0.7, TieMargin: 0}, 0.7, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opts GroupOptions
			if tc.cfg != nil {
				tc.cfg.apply(&opts)
			}
			threshold, margin := effectiveGroupingParams(opts)
			if threshold != tc.wantThreshold || margin != tc.wantMargin {
				t.Errorf("effective = (%v, %v), want (%v, %v)", threshold, margin, tc.wantThreshold, tc.wantMargin)
			}
		})
	}
}

// TestDistillGroupingConfig_ReachesGroupLearners: values read from
// config.yaml and applied to GroupOptions change GroupLearners' decisions
// — a raised threshold rejects a match the default accepts, and a zero
// margin turns the default's tie-breaker into a plain assignment.
func TestDistillGroupingConfig_ReachesGroupLearners(t *testing.T) {
	const id = "auth-20260101T000001-alice"
	run := func(t *testing.T, configBody string, articles []GroupArticle, emb *mockEmbedder) AssignmentDecision {
		t.Helper()
		vaultDir := writeDistillConfig(t, t.TempDir(), configBody)
		cfg := resolveDistillGroupingConfig(vaultDir, "")
		opts := GroupOptions{Embedder: emb}
		cfg.apply(&opts)
		themes := GroupLearners(context.Background(), GroupInput{
			InScope:  []string{id},
			Texts:    map[string]string{id: "authx"},
			Articles: articles,
		}, opts)
		if len(themes) != 1 || len(themes[0].Decisions) != 1 {
			t.Fatalf("themes = %v, want one theme with one decision", themes)
		}
		return themes[0].Decisions[0]
	}

	t.Run("threshold", func(t *testing.T) {
		emb := newMockEmbedder(true)
		emb.vectors["authx"] = []float32{1, 0}
		emb.vectors["mid"] = []float32{0.6, 0.8} // cosine 0.6
		articles := []GroupArticle{{Name: "mid", Path: ".uf/dewey/compiled/mid.md", Text: "mid"}}

		if d := run(t, "distill: {}\n", articles, emb); d.Source != DecisionEmbeddingDistance || d.TargetTheme != "mid" {
			t.Fatalf("default threshold: decision = %+v, want embedding assignment onto mid", d)
		}
		d := run(t, "distill:\n  similarity_threshold: 0.7\n", articles, emb)
		if d.Source != DecisionTagFallback || d.TargetTheme != "auth" {
			t.Errorf("threshold 0.7: decision = %+v, want the 0.6 match rejected and a tag fallback onto auth", d)
		}
	})

	t.Run("tie margin", func(t *testing.T) {
		emb := newMockEmbedder(true)
		emb.vectors["authx"] = []float32{1, 0}
		emb.vectors["near-a"] = []float32{1, 0}   // cosine 1.0
		emb.vectors["near-b"] = []float32{99, 14} // cosine ≈ 0.990
		articles := []GroupArticle{
			{Name: "near-a", Path: ".uf/dewey/compiled/near-a.md", Text: "near-a"},
			{Name: "near-b", Path: ".uf/dewey/compiled/near-b.md", Text: "near-b"},
		}

		if d := run(t, "distill: {}\n", articles, emb); d.Source != DecisionTieBreaker {
			t.Fatalf("default margin: source = %q, want %q", d.Source, DecisionTieBreaker)
		}
		d := run(t, "distill:\n  tie_margin: 0\n", articles, emb)
		if d.Source != DecisionEmbeddingDistance || d.TargetTheme != "near-a" {
			t.Errorf("margin 0: decision = %+v, want a plain embedding assignment onto near-a", d)
		}
	})
}

// TestDistillGroupLearners_RecordsGroupingConfig: the group_learners
// handler reads the vault's distill section and reports the values it
// grouped with, and their sources, in the result.
func TestDistillGroupLearners_RecordsGroupingConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // isolate from the real global config
	dir, _ := initDistillFixtureRepo(t)
	vaultCfgDir := writeDistillConfig(t, filepath.Join(dir, deweyWorkspaceDir),
		"distill:\n  similarity_threshold: 0.62\n  tie_margin: 0.8\n")
	d := NewDistill(nil, nil, testSynth{}, dir)

	res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{InScope: expectedFixtureInScope()})
	if err != nil {
		t.Fatalf("GroupLearners returned err %v, want result", err)
	}
	var payload distillGroupResult
	decodeToolJSON(t, "group_learners", res, &payload)
	g := payload.Grouping
	if g.SimilarityThreshold != 0.62 || g.SimilarityThresholdSource != filepath.Join(vaultCfgDir, "config.yaml") {
		t.Errorf("threshold = %v from %q, want 0.62 from the vault config", g.SimilarityThreshold, g.SimilarityThresholdSource)
	}
	if g.TieMargin != 0.05 || g.TieMarginSource != "default" || len(g.Warnings) != 1 {
		t.Errorf("margin = %v from %q (warnings %v), want invalid 0.8 to fall back to default 0.05 with a warning",
			g.TieMargin, g.TieMarginSource, g.Warnings)
	}
}
