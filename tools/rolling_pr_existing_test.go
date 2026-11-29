package tools

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Regression tests for unbound-force/dewey#295: a theme that joins an
// existing compiled article must add to it, never replace it; PRs name
// their head so fork checkouts work; and missing PR labels are created.

const existingAuthArticle = `---
tier: validated
compiled_by: dewey compile
sources:
  - auth-20250101T000001-old
topic: auth
---

# Auth

Validated prose a human reviewed.
`

// TestManageRollingPRs_CreateKeepsExistingArticle runs the create path
// for a theme whose article already exists on the base: the branch's
// article keeps the validated prose and its old source, adds the new
// member's section and source, and is marked draft.
func TestManageRollingPRs_CreateKeepsExistingArticle(t *testing.T) {
	const alice = "auth-20260101T000001-alice"
	texts := map[string]string{alice: rollingFixtureLearning("auth", "Alice's auth learning.")}
	vault := initRollingPRFixture(t, texts)
	const articlePath = ".uf/dewey/compiled/auth.md"
	writeFixtureFile(t, vault, articlePath, existingAuthArticle)
	rollingGit(t, vault, "add", ".")
	rollingGit(t, vault, "commit", "-q", "-m", "compiled article")
	rollingGit(t, vault, "push", "-q", "origin", "main")

	gh := newFakeGH(t, 21)
	results, err := ManageRollingPRs(context.Background(),
		RollingPROptions{VaultDir: vault, GhRunner: gh},
		RollingPRInput{Themes: []Theme{distillTestTheme("auth", articlePath, alice)}, Texts: texts})
	if err != nil {
		t.Fatalf("ManageRollingPRs: %v", err)
	}
	if len(results) != 1 || results[0].State != RollingPRCreated {
		t.Fatalf("results = %+v, want one created", results)
	}
	branch := AssignThemeBranches([]string{"auth"})["auth"]
	got := remoteFile(t, vault, branch, articlePath)
	for _, want := range []string{"Validated prose a human reviewed.", "# Auth", "## " + alice, "Alice's auth learning.", "tier: draft", "compiled_by: dewey compile"} {
		if !strings.Contains(got, want) {
			t.Errorf("article missing %q:\n%s", want, got)
		}
	}
	if srcs := parseArticleSources(got); !reflect.DeepEqual(srcs, []string{"auth-20250101T000001-old", alice}) {
		t.Errorf("sources = %v, want the old source plus %s", srcs, alice)
	}
	if strings.Contains(got, "tier: validated") {
		t.Errorf("article still claims validated after unreviewed additions:\n%s", got)
	}
	// The PR names its head (a local-path remote has no owner).
	if len(gh.createArgs) != 1 || !hasArgPair(gh.createArgs[0], "--head", branch) {
		t.Errorf("pr create args = %v, want --head %s", gh.createArgs, branch)
	}
	// The labels were made sure of before the create.
	for _, l := range []string{LabelHumanGate, LabelDeweyDistill} {
		if !containsLabel(gh.labelsCreated, l) {
			t.Errorf("label %q not ensured; created %v", l, gh.labelsCreated)
		}
	}
}

func hasArgPair(args []string, flag, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}

func TestRenderThemeArticle(t *testing.T) {
	const old = "auth-20250101T000001-old"
	const alice = "auth-20260101T000001-alice"
	texts := map[string]string{
		old:   rollingFixtureLearning("auth", "Old learning."),
		alice: rollingFixtureLearning("auth", "Alice's auth learning."),
	}

	t.Run("no base renders a fresh draft", func(t *testing.T) {
		got, _, err := RenderThemeArticle("", distillTestTheme("auth", "", alice), texts, DistillTierDraft)
		want, _, _ := RenderDraftArticle(distillTestTheme("auth", "", alice), texts, DistillTierDraft)
		if err != nil || got != want {
			t.Fatalf("got %q, %v; want the draft render", got, err)
		}
	})

	t.Run("already cited members leave the base unchanged", func(t *testing.T) {
		got, _, err := RenderThemeArticle(existingAuthArticle, distillTestTheme("auth", "x", old), texts, DistillTierDraft)
		if err != nil || got != existingAuthArticle {
			t.Fatalf("got %q, %v; want the base unchanged", got, err)
		}
	})

	t.Run("only new members are appended", func(t *testing.T) {
		got, _, err := RenderThemeArticle(existingAuthArticle, distillTestTheme("auth", "x", old, alice), texts, DistillTierDraft)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(got, "## "+old) || !strings.Contains(got, "## "+alice) {
			t.Errorf("want only %s appended:\n%s", alice, got)
		}
		again, _, _ := RenderThemeArticle(got, distillTestTheme("auth", "x", old, alice), texts, DistillTierDraft)
		if again != got {
			t.Errorf("re-render changed the article (not idempotent):\n%s", again)
		}
	})

	t.Run("inline sources list", func(t *testing.T) {
		base := "---\ntier: validated\nsources: [" + old + "]\n---\n\nBody.\n"
		got, _, err := RenderThemeArticle(base, distillTestTheme("auth", "x", alice), texts, DistillTierDraft)
		if err != nil {
			t.Fatal(err)
		}
		if srcs := parseArticleSources(got); !reflect.DeepEqual(srcs, []string{old, alice}) {
			t.Errorf("sources = %v:\n%s", srcs, got)
		}
	})

	t.Run("base without frontmatter keeps its text", func(t *testing.T) {
		got, _, err := RenderThemeArticle("Loose notes.\n", distillTestTheme("auth", "x", alice), texts, DistillTierDraft)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(got, "---\n") || !strings.Contains(got, "Loose notes.") || !strings.Contains(got, "## "+alice) {
			t.Errorf("got:\n%s", got)
		}
	})

	t.Run("validated tier refused", func(t *testing.T) {
		if _, _, err := RenderThemeArticle(existingAuthArticle, distillTestTheme("auth", "x", alice), texts, "validated"); err == nil {
			t.Error("want the tier guard to refuse validated")
		}
	})

	t.Run("render that would drop a cited source is refused", func(t *testing.T) {
		base := "---\ntier: draft\nsources:\n  - \"auth-1: Flowers: Jay\"\ntopic: auth\n---\n\nBody.\n"
		got, _, err := RenderThemeArticle(base, distillTestTheme("auth", "x", alice), texts, DistillTierDraft)
		if err == nil || !strings.Contains(err.Error(), "would drop cited source") {
			t.Fatalf("want refusal for a render that drops a cited source, got err=%v", err)
		}
		if got != "" {
			t.Errorf("refused render must return no content, got:\n%s", got)
		}
	})
}

func TestOwnerFromRemoteURL(t *testing.T) {
	cases := map[string]string{
		"git@github.com:jflowers/unbound-force.git":     "jflowers",
		"https://github.com/jflowers/unbound-force.git": "jflowers",
		"https://github.com/jflowers/unbound-force":     "jflowers",
		"ssh://git@github.com/jflowers/dewey.git":       "jflowers",
		"/tmp/remote.git":              "",
		"../remote.git":                "",
		"https://github.com/onlyowner": "",
		"file:///tmp/remote.git":       "",
	}
	for in, want := range cases {
		if got := ownerFromRemoteURL(in); got != want {
			t.Errorf("ownerFromRemoteURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnsureLabels(t *testing.T) {
	gh := newFakeGH(t, 1)
	gh.existingLabels = map[string]bool{LabelHumanGate: true}
	e := &gitEnv{dir: t.TempDir(), gh: gh}
	if err := e.ensureLabels(context.Background(), LabelHumanGate, LabelDeweyDistill); err != nil {
		t.Fatalf("existing label must not fail: %v", err)
	}
	if err := e.ensureLabels(context.Background(), LabelHumanGate, LabelDeweyDistill); err != nil {
		t.Fatal(err)
	}
	if want := []string{LabelHumanGate, LabelDeweyDistill}; !reflect.DeepEqual(gh.labelsCreated, want) {
		t.Errorf("label creates = %v, want each label once: %v", gh.labelsCreated, want)
	}
}

func TestEnsureLabels_CreateFailure(t *testing.T) {
	gh := newFakeGH(t, 1)
	gh.failLabelCreate = map[string]string{LabelDeweyDistill: "gh: Some HTTP 500"}
	e := &gitEnv{dir: t.TempDir(), gh: gh}
	err := e.ensureLabels(context.Background(), LabelDeweyDistill)
	if err == nil || !strings.Contains(err.Error(), LabelDeweyDistill) {
		t.Fatalf("want a gh failure naming %s, got err=%v", LabelDeweyDistill, err)
	}
}

func TestEnsureLabels_RunError(t *testing.T) {
	gh := newFakeGH(t, 1)
	gh.runErr = fmt.Errorf("spawn: gh not found")
	e := &gitEnv{dir: t.TempDir(), gh: gh}
	err := e.ensureLabels(context.Background(), LabelHumanGate)
	if err == nil || !strings.Contains(err.Error(), "gh label create") || !strings.Contains(err.Error(), "spawn") {
		t.Fatalf("want the wrapped run error, got err=%v", err)
	}
}

func TestCreatePRUsesOwnerQualifiedHead(t *testing.T) {
	const alice = "auth-20260101T000001-alice"
	texts := map[string]string{alice: rollingFixtureLearning("auth", "Alice's auth learning.")}
	vault := initRollingPRFixture(t, texts)
	rollingGit(t, vault, "remote", "set-url", "origin", "https://github.com/someowner/dewey.git")
	gh := newFakeGH(t, 31)
	env, err := newGitEnv(RollingPROptions{VaultDir: vault, GhRunner: gh})
	if err != nil {
		t.Fatalf("newGitEnv: %v", err)
	}
	env.baseBranch = "main"
	if _, err := env.createPR(context.Background(), distillTestTheme("auth", "", alice), "dewey-distill/auth", ReviewQueueArticle{Title: "auth"}); err != nil {
		t.Fatalf("createPR: %v", err)
	}
	if len(gh.createArgs) != 1 || !hasArgPair(gh.createArgs[0], "--head", "someowner:dewey-distill/auth") {
		t.Errorf("pr create args = %v, want --head someowner:dewey-distill/auth", gh.createArgs)
	}
	labelIdx, createIdx := -1, -1
	for i, c := range gh.orderedCalls {
		if labelIdx < 0 && strings.HasPrefix(c, "label create "+LabelHumanGate) {
			labelIdx = i
		}
		if createIdx < 0 && strings.HasPrefix(c, "pr create") {
			createIdx = i
		}
	}
	if labelIdx < 0 || createIdx < 0 || labelIdx > createIdx {
		t.Errorf("labels must be ensured before pr create; ordered calls: %v", gh.orderedCalls)
	}
}

func TestSplitFrontmatter(t *testing.T) {
	cases := []struct {
		name    string
		content string
		front   string
		body    string
		ok      bool
	}{
		{"normal", "---\ntier: draft\n---\n\nBody.\n", "tier: draft", "Body.\n", true},
		{"crlf normalized", "---\r\ntier: draft\r\n---\r\n\r\nBody.\r\n", "tier: draft", "Body.\n", true},
		{"unterminated fence", "---\ntier: draft\n", "", "---\ntier: draft\n", false},
		{"no fence", "Body only\n", "", "Body only\n", false},
		{"no newline after closing fence", "---\na: b\n---", "a: b", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			front, body, ok := splitFrontmatter(tc.content)
			if front != tc.front || body != tc.body || ok != tc.ok {
				t.Errorf("splitFrontmatter(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tc.content, front, body, ok, tc.front, tc.body, tc.ok)
			}
		})
	}
}

func TestRenderSourcesBlock(t *testing.T) {
	if got := renderSourcesBlock(nil); got != "sources:" {
		t.Errorf("renderSourcesBlock(nil) = %q, want %q", got, "sources:")
	}
	if got := renderSourcesBlock([]string{"a", "b"}); got != "sources:\n  - a\n  - b" {
		t.Errorf("renderSourcesBlock([a b]) = %q, want %q", got, "sources:\n  - a\n  - b")
	}
}

func TestSetFrontmatterLine(t *testing.T) {
	if got := setFrontmatterLine("tier: draft\nsources:\n  - one\n  - two\ntopic: auth", "sources", "sources: [x]"); got != "tier: draft\nsources: [x]\ntopic: auth" {
		t.Errorf("setFrontmatterLine replace = %q, want %q", got, "tier: draft\nsources: [x]\ntopic: auth")
	}
	if got := setFrontmatterLine("tier: draft", "topic", "topic: auth"); got != "tier: draft\ntopic: auth" {
		t.Errorf("setFrontmatterLine append = %q, want %q", got, "tier: draft\ntopic: auth")
	}
}
