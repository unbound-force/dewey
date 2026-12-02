package tools

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// Tests for the citation support check, the repair turn (#343), and the
// rewrite measures (#344).

const (
	supA = "auth-20261101T000001-alice"
	supB = "auth-20261102T000002-bob"
)

func TestSplitSupportUnits(t *testing.T) {
	body := "## Section\n\n" +
		"Old fact one. New fact two [" + supA + "]. Third fact, e.g. a detail. Fourth. [" + supB + "]\n\n" +
		"- Item `a.b` stays whole [" + supA + ", " + supB + "]\n" +
		"- Second item.\n\n" +
		"```\ncode. [" + supA + "]\n```\n\n" +
		"| row | value 1.5 [" + supB + "] |\n"
	got := splitSupportUnits(body)
	want := []supportUnit{
		{text: "Old fact one.", ids: nil},
		{text: "New fact two .", ids: []string{supA}},
		{text: "Third fact, e.g. a detail.", ids: nil},
		{text: "Fourth.", ids: []string{supB}},
		{text: "- Item `a.b` stays whole", ids: []string{supA, supB}},
		{text: "- Second item.", ids: nil},
		{text: "| row | value 1.5 |", ids: []string{supB}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("units:\n got %#v\nwant %#v", got, want)
	}
}

func TestSplitSupportUnits_NonCitationBracketsAreProse(t *testing.T) {
	got := splitSupportUnits("Saw [71-75] and [a link](x) here. [" + supA + "]")
	if len(got) != 1 || !reflect.DeepEqual(got[0].ids, []string{supA}) || !strings.Contains(got[0].text, "[71-75]") {
		t.Errorf("units = %#v", got)
	}
}

func supportLabels(sentence string) []string {
	var out []string
	for _, tok := range supportTokens(sentence) {
		out = append(out, tok.label)
	}
	return out
}

func TestSupportTokens(t *testing.T) {
	got := supportLabels("PR #860 and unbound-force/website#342 changed `base_ms()` in 2026 on 2026-10-25 " +
		"per FR-012 and RD-FR-026 at commit 1c11f8b in v3.14.0: 1,612 lines, a 600s timeout, 7 tries, `[74,78]`, see https://x.test/9999.")
	want := []string{"`base_ms`", "#860", "#342", "2026-10-25", "FR-012", "RD-FR-026", "1c11f8b", "v3.14.0", "1,612", "600", "74", "78"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tokens:\n got %v\nwant %v", got, want)
	}
	if got := supportLabels("A plain sentence with no figures, in 2026."); len(got) != 0 {
		t.Errorf("tokens of a plain sentence = %v, want none", got)
	}
}

func TestCheckCitationSupport(t *testing.T) {
	sources := map[string]string{
		supA: "The fail-fast test covers PR #860 and the 600s base_ms fallback; total 1612 lines.",
		supB: "Ranges FR-001..FR-010 apply; see uf.fix-ci.",
	}
	base := "The gate shipped in #777 after review."
	cases := []struct {
		name string
		body string
		n    int      // expected problems
		want []string // substrings the problems must contain
	}{
		{"cited and supported", "PR #860 hit the `base_ms` fallback at 600s, over 1,612 lines. [" + supA + "]", 0, nil},
		{"identifier by its parts", "`FR-001..010` and `/uf.fix-ci` hold. [" + supB + "]", 0, nil},
		{"date from the identity's timestamp", "Observed on 2026-11-01. [" + supA + "]", 0, nil},
		{"carried-forward base text needs no citation", "The gate shipped in #777 after review.", 0, nil},
		{"base fact under a new citation", "The gate shipped in #777. [" + supA + "]", 1, []string{"cites [" + supA + "]", "#777"}},
		{"new fact without a citation", "PR #860 failed.", 1, []string{"has no citation", "#860"}},
		{"one problem per sentence", "PR #999 broke. [" + supA + "] Then #860 broke.", 2, []string{"#999", "has no citation"}},
		{"uncached source falls back to the base", "Shipped in #777. [auth-20250101T000000-old]", 0, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := checkCitationSupport(tc.body, base, sources)
			if len(got) != tc.n {
				t.Fatalf("problems = %q, want %d", got, tc.n)
			}
			joined := strings.Join(got, "\n")
			for _, w := range tc.want {
				if !strings.Contains(joined, w) {
					t.Errorf("problems %q missing %q", got, w)
				}
			}
		})
	}
}

func TestCheckCitationSupport_BoundsProblems(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < maxSupportProblems+5; i++ {
		sb.WriteString("Broke #12345. ")
	}
	// Identical sentences collapse to one token each, but every sentence is
	// its own unit, so the bound applies.
	if got := checkCitationSupport(sb.String(), "", nil); len(got) != maxSupportProblems {
		t.Errorf("problems = %d, want the bound %d", len(got), maxSupportProblems)
	}
}

// seqSynth answers from a script of outputs and records each prompt.
type seqSynth struct {
	testSynth
	mu      sync.Mutex
	outs    []string
	errs    []error
	prompts []string
}

func (s *seqSynth) Synthesize(_ context.Context, prompt string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := len(s.prompts)
	s.prompts = append(s.prompts, prompt)
	if i < len(s.errs) && s.errs[i] != nil {
		return "", s.errs[i]
	}
	if i < len(s.outs) {
		return s.outs[i], nil
	}
	return "", errors.New("no scripted output")
}

func supportTheme() (Theme, map[string]string) {
	texts := map[string]string{synthAlice: rollingFixtureLearning("auth", "PR #860 broke the 600s fallback.")}
	return distillTestTheme("auth", "", synthAlice), texts
}

func TestComposeThemeArticle_RepairsUnsupportedCitation(t *testing.T) {
	theme, texts := supportTheme()
	synth := &seqSynth{outs: []string{
		"PR #860 broke the 600s fallback, also #999. [" + synthAlice + "]\n",
		"PR #860 broke the 600s fallback. [" + synthAlice + "]\n",
	}}
	got, err := composeThemeArticle(context.Background(), synth, "", theme, texts, 0, fixedNow())
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	if len(synth.prompts) != 2 {
		t.Fatalf("calls = %d, want the first plus one repair", len(synth.prompts))
	}
	repair := synth.prompts[1]
	for _, want := range []string{"<previous-output>\nPR #860 broke the 600s fallback, also #999.", "## Verification problems", "#999", "change nothing else"} {
		if !strings.Contains(repair, want) {
			t.Errorf("repair prompt missing %q:\n%s", want, repair)
		}
	}
	if len(got.Repaired) != 1 || !strings.Contains(got.Repaired[0], "#999") {
		t.Errorf("Repaired = %q, want the #999 problem", got.Repaired)
	}
	if strings.Contains(got.Content, "#999") {
		t.Errorf("the unsupported fact survived:\n%s", got.Content)
	}
}

func TestComposeThemeArticle_RepairsUnknownCitation(t *testing.T) {
	theme, texts := supportTheme()
	synth := &seqSynth{outs: []string{
		"PR #860 broke. [auth-20260510T000000-stranger]\n",
		"PR #860 broke. [" + synthAlice + "]\n",
	}}
	got, err := composeThemeArticle(context.Background(), synth, "", theme, texts, 0, fixedNow())
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	if len(got.Repaired) != 1 || !strings.Contains(got.Repaired[0], "auth-20260510T000000-stranger") {
		t.Errorf("Repaired = %q, want the unknown identity", got.Repaired)
	}
}

func TestComposeThemeArticle_SkipsAfterFailedRepair(t *testing.T) {
	theme, texts := supportTheme()
	bad := "PR #999 broke. [" + synthAlice + "]\n"
	synth := &seqSynth{outs: []string{bad, bad}}
	_, err := composeThemeArticle(context.Background(), synth, "", theme, texts, 0, fixedNow())
	se, ok := asThemeSynthesisError(err)
	if !ok || !strings.Contains(se.reason, "after one repair turn") || !strings.Contains(se.reason, "#999") {
		t.Fatalf("err = %v, want a skip after one repair naming #999", err)
	}
	if len(synth.prompts) != 2 {
		t.Errorf("calls = %d, want exactly one repair", len(synth.prompts))
	}
}

func TestComposeThemeArticle_ProviderFailureIsNotRepaired(t *testing.T) {
	theme, texts := supportTheme()
	synth := &seqSynth{errs: []error{errors.New("gateway timeout")}}
	_, err := composeThemeArticle(context.Background(), synth, "", theme, texts, 0, fixedNow())
	if se, ok := asThemeSynthesisError(err); !ok || !strings.Contains(se.reason, "gateway timeout") {
		t.Fatalf("err = %v, want the provider failure", err)
	}
	if len(synth.prompts) != 1 {
		t.Errorf("calls = %d, want no repair after a provider failure", len(synth.prompts))
	}
}

func TestComposeThemeArticle_RepairCallFailure(t *testing.T) {
	theme, texts := supportTheme()
	synth := &seqSynth{outs: []string{"PR #999 broke. [" + synthAlice + "]\n"}, errs: []error{nil, errors.New("rate limited")}}
	_, err := composeThemeArticle(context.Background(), synth, "", theme, texts, 0, fixedNow())
	if se, ok := asThemeSynthesisError(err); !ok || !strings.Contains(se.reason, "the repair call failed: rate limited") {
		t.Fatalf("err = %v, want the repair call's failure", err)
	}
}

func TestRewriteStats(t *testing.T) {
	base := "Para one\nwrapped.\n\nPara two.\n\nPara three."
	body := "Para one wrapped.\n\nPara two, revised.\n\nPara three.\n\nA new paragraph. [x]"
	b, kept, n := rewriteStats(base, body)
	if b != 3 || kept != 2 || n != 2 {
		t.Errorf("stats = %d/%d/%d, want 3 base, 2 kept (rewrapping ignored), 2 new or revised", b, kept, n)
	}
}

func TestComposeThemeArticle_ReportsRewrite(t *testing.T) {
	got, err := composeThemeArticle(context.Background(), testSynth{}, existingAuthArticle,
		distillTestTheme("auth", "x", synthOld, synthAlice), synthTexts(), 0, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseParagraphs != 1 || got.KeptParagraphs != 1 || got.NewParagraphs != 1 {
		t.Errorf("rewrite = %d/%d/%d, want the one base paragraph kept and one added",
			got.BaseParagraphs, got.KeptParagraphs, got.NewParagraphs)
	}
	if s := rewriteSummary(got); s != "1 of 1 existing paragraphs kept word for word; 1 new or revised" {
		t.Errorf("summary = %q", s)
	}
}

func TestDistillSynthesisPrompt_PerSentenceAndVerbatim(t *testing.T) {
	prompt := buildDistillSynthesisPrompt("auth", "Existing.", []freshLearning{{ID: synthAlice, Body: "x"}})
	for _, want := range []string{
		"exactly as it is, word for word",
		"Add each new learning's facts in new sentences",
		"Cite per sentence.",
		"A bracket covers only the sentence it ends",
		"This is checked mechanically",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

func TestRenderReviewQueueBody_RewriteAndRepairs(t *testing.T) {
	body := RenderReviewQueueBody([]ReviewQueueArticle{{
		Title: "auth", Path: ".uf/dewey/compiled/auth.md",
		Rewrite:  "3 of 4 existing paragraphs kept word for word; 2 new or revised",
		Repaired: []string{`"PR #999 broke." cites [x], but none of those learnings mentions #999`},
	}})
	for _, want := range []string{
		"**Rewrite**: 3 of 4 existing paragraphs kept word for word; 2 new or revised",
		"**Repaired after verification**",
		"none of those learnings mentions",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}
