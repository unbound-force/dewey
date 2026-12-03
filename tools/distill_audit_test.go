package tools

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

// Tests for #357: the citation audit gates distill PRs that merge
// without a person.

const auditBase = "Existing fact one. [" + synthOld + "]\n\nExisting fact two, uncited.\n"

func TestNewCitedUnits(t *testing.T) {
	body := auditBase + "\nAlice's fact. [" + synthAlice + "] Uncited new sentence.\n\nBob's fact. [" + synthBob + "]\n"
	got := newCitedUnits(auditBase, body)
	var texts []string
	for _, u := range got {
		texts = append(texts, u.text)
	}
	if want := []string{"Alice's fact.", "Bob's fact."}; !reflect.DeepEqual(texts, want) {
		t.Fatalf("new cited units = %q, want %q (carried-forward and uncited sentences are not judged)", texts, want)
	}
	if !reflect.DeepEqual(got[0].ids, []string{synthAlice}) {
		t.Errorf("ids = %v", got[0].ids)
	}
	if units := newCitedUnits(auditBase, auditBase); len(units) != 0 {
		t.Errorf("an unchanged article has %d new cited units", len(units))
	}
}

func TestSampleUnits(t *testing.T) {
	var units []supportUnit
	for i := 0; i < 10; i++ {
		units = append(units, supportUnit{text: fmt.Sprintf("Sentence %d.", i), ids: []string{synthAlice}})
	}
	if got := sampleUnits(units, 10, "auth"); len(got) != 10 {
		t.Errorf("sampling all of 10 kept %d", len(got))
	}
	if got := sampleUnits(units, 50, "auth"); len(got) != 10 {
		t.Errorf("sampling more than there are kept %d", len(got))
	}
	a, b := sampleUnits(units, 4, "auth"), sampleUnits(units, 4, "auth")
	if len(a) != 4 || !reflect.DeepEqual(a, b) {
		t.Fatalf("sample is not deterministic: %v vs %v", a, b)
	}
	if !slices.IsSortedFunc(a, func(x, y supportUnit) int { return strings.Compare(x.text, y.text) }) {
		t.Errorf("sample lost the article's order: %v", a)
	}
	if reflect.DeepEqual(a, sampleUnits(units, 4, "billing")) {
		t.Errorf("a different seed picked the same sample (unlikely): %v", a)
	}
}

func TestParseAuditVerdicts(t *testing.T) {
	ok := `Here you go: [{"item": 2, "verdict": "partial", "why": "detail"}, {"item": 1, "verdict": "SUPPORTED"}]`
	got, err := parseAuditVerdicts(ok, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Verdict != AuditSupported || got[1].Verdict != AuditPartial || got[1].Why != "detail" {
		t.Errorf("verdicts = %+v", got)
	}
	for _, tc := range []struct{ name, raw string }{
		{"no array", "all supported"},
		{"not json", "[item 1: SUPPORTED]"},
		{"missing item", `[{"item": 1, "verdict": "SUPPORTED"}]`},
		{"duplicate item", `[{"item": 1, "verdict": "SUPPORTED"}, {"item": 1, "verdict": "PARTIAL"}]`},
		{"item out of range", `[{"item": 1, "verdict": "SUPPORTED"}, {"item": 3, "verdict": "SUPPORTED"}]`},
		{"unknown verdict", `[{"item": 1, "verdict": "SUPPORTED"}, {"item": 2, "verdict": "MAYBE"}]`},
	} {
		if _, err := parseAuditVerdicts(tc.raw, 2); err == nil {
			t.Errorf("%s: parsed %q", tc.name, tc.raw)
		}
	}
}

// auditJudge answers synthesis prompts like testSynth and audit prompts
// with a scripted reply (or error), recording the audit prompts.
type auditJudge struct {
	testSynth
	reply    string
	judgeErr error
	mu       sync.Mutex
	audits   []string
}

func (a *auditJudge) Synthesize(ctx context.Context, prompt string) (string, error) {
	if !strings.HasPrefix(prompt, "You are auditing citations") {
		return a.testSynth.Synthesize(ctx, prompt)
	}
	a.mu.Lock()
	a.audits = append(a.audits, prompt)
	a.mu.Unlock()
	if a.judgeErr != nil {
		return "", a.judgeErr
	}
	return a.reply, nil
}

func TestAuditCitations(t *testing.T) {
	body := auditBase + "\nAlice's fact. [" + synthAlice + "]\n\nBob's fact. [" + synthBob + ", " + synthCarol + "]\n"
	texts := synthTexts()
	lookup := func(id string) (string, bool) { t, ok := texts[id]; return t, ok }
	ctx := context.Background()

	if a := auditCitations(ctx, &auditJudge{}, auditBase, body, 0, "auth", lookup); a != nil {
		t.Errorf("audit_sample 0 audited: %+v", a)
	}
	if a := auditCitations(ctx, &auditJudge{}, auditBase, auditBase, 4, "auth", lookup); a != nil {
		t.Errorf("nothing new to judge, but audited: %+v", a)
	}

	judge := &auditJudge{reply: `[{"item":1,"verdict":"SUPPORTED"},{"item":2,"verdict":"UNSUPPORTED","why":"Bob never said it"}]`}
	a := auditCitations(ctx, judge, auditBase, body, 4, "auth", lookup)
	if a == nil || a.Candidates != 2 || a.Sampled != 2 || a.Supported != 1 || a.Unsupported != 1 || a.Model != "test-model" {
		t.Fatalf("audit = %+v", a)
	}
	if !a.Holds() || len(a.Findings) != 1 || a.Findings[0].Sentence != "Bob's fact." ||
		!reflect.DeepEqual(a.Findings[0].IDs, []string{synthBob, synthCarol}) || a.Findings[0].Why != "Bob never said it" {
		t.Errorf("findings = %+v, holds = %v", a.Findings, a.Holds())
	}
	prompt := judge.audits[0]
	for _, want := range []string{"Sentence: Alice's fact.", "### Learning " + synthAlice, "Alice's auth learning.", "### Learning " + synthCarol} {
		if !strings.Contains(prompt, want) {
			t.Errorf("audit prompt missing %q", want)
		}
	}
	if strings.Contains(prompt, synthOld) || strings.Contains(prompt, "Existing fact one") {
		t.Errorf("audit prompt shows carried-forward text or uncited learnings:\n%s", prompt)
	}

	passing := auditCitations(ctx, &auditJudge{reply: `[{"item":1,"verdict":"SUPPORTED"},{"item":2,"verdict":"PARTIAL","why":"overstated"}]`}, auditBase, body, 4, "auth", lookup)
	if passing.Holds() || passing.Partial != 1 || len(passing.Findings) != 1 {
		t.Errorf("a partial verdict held or went unreported: %+v", passing)
	}
	if !strings.Contains(passing.Summary(), "2 of 2 new cited sentences judged: 1 supported, 1 partial, 0 unsupported") {
		t.Errorf("summary = %q", passing.Summary())
	}

	for name, judge := range map[string]*auditJudge{
		"judge call fails":  {judgeErr: errors.New("model offline")},
		"unparseable reply": {reply: "looks fine"},
	} {
		a := auditCitations(ctx, judge, auditBase, body, 4, "auth", lookup)
		if a == nil || a.Error == "" || !a.Holds() || !strings.HasPrefix(a.Summary(), "could not run: ") {
			t.Errorf("%s: audit = %+v; want an error that holds", name, a)
		}
	}
	if a := auditCitations(ctx, nil, auditBase, body, 4, "auth", lookup); a == nil || !a.Holds() {
		t.Errorf("no judge: audit = %+v; want a hold", a)
	}
	var nilAudit *CitationAudit
	if nilAudit.Holds() || nilAudit.Summary() != "" {
		t.Error("a nil audit holds or renders")
	}
}

func TestBuildAuditPrompt_BoundsAndMissingLearnings(t *testing.T) {
	// 12001 bytes: the cut at byte 6000 lands mid-é, so the backup
	// branch has to run (a byte-aligned fixture never exercised it).
	long := "x" + strings.Repeat("é", maxAuditSourceChars)
	prompt := buildAuditPrompt([]supportUnit{{text: "A.", ids: []string{"long", "gone"}}}, func(id string) (string, bool) {
		if id == "long" {
			return long, true
		}
		return "", false
	})
	if !strings.Contains(prompt, "(this learning's text is not available)") {
		t.Error("a missing learning is not named as missing")
	}
	if strings.Contains(prompt, long) || !strings.Contains(prompt, " …") {
		t.Error("a long learning was not cut")
	}
	// The cut backs up exactly one byte: "x" plus 2999 é's (5999
	// bytes). Present proves the text survived; the 3000-é run being
	// absent below proves the cut is real.
	want := "x" + strings.Repeat("é", maxAuditSourceChars/2-1)
	if !strings.Contains(prompt, want) {
		t.Error("the cut backed up past the whole text")
	}
	if strings.Contains(prompt, strings.Repeat("é", maxAuditSourceChars/2)) {
		t.Error("the cut split a rune or dropped the text")
	}
}

// TestTruncateUTF8 pins the rune-safety of the audit prompt's source
// cut directly: an ASCII text cuts at exactly n bytes, and a cut that
// would split a multi-byte rune backs up to the rune's start instead.
func TestTruncateUTF8(t *testing.T) {
	ascii := strings.Repeat("a", maxAuditSourceChars+7)
	if got := truncateUTF8(ascii, maxAuditSourceChars); got != ascii[:maxAuditSourceChars] {
		t.Errorf("ascii cut = %d bytes, want %d", len(got), maxAuditSourceChars)
	}
	// "x" shifts the cut into the middle of the 3000th é (byte 6000 is
	// é's second byte), so the cut backs up one byte and the result
	// stays valid UTF-8.
	mixed := "x" + strings.Repeat("é", maxAuditSourceChars)
	got := truncateUTF8(mixed, maxAuditSourceChars)
	if want := "x" + strings.Repeat("é", maxAuditSourceChars/2-1); got != want {
		t.Errorf("mid-rune cut = %d bytes, want the %d-byte backup", len(got), len(want))
	}
	if !utf8.ValidString(got) {
		t.Error("the mid-rune cut produced invalid UTF-8")
	}
}

func TestResolveDistillGroupingConfig_MergeAndAudit(t *testing.T) {
	root := t.TempDir()
	cfg := resolveDistillGroupingConfig(root, "")
	if cfg.Merge != DistillMergeHuman || cfg.AuditSample != defaultAuditSample || cfg.MergeSource != "default" || cfg.AuditSampleSource != "default" {
		t.Errorf("defaults = %s (%s), %d (%s)", cfg.Merge, cfg.MergeSource, cfg.AuditSample, cfg.AuditSampleSource)
	}
	for _, tc := range []struct {
		name, body  string
		merge       string
		sample      int
		warnings    int
		mergeSource string
	}{
		{"auto", "distill:\n  merge: auto\n", DistillMergeAuto, defaultAuditSample, 0, "config.yaml"},
		{"auto with sample", "distill:\n  merge: auto\n  audit_sample: 10\n", DistillMergeAuto, 10, 0, "config.yaml"},
		{"human, audit off", "distill:\n  merge: human\n  audit_sample: 0\n", DistillMergeHuman, 0, 0, "config.yaml"},
		{"auto needs the audit", "distill:\n  merge: auto\n  audit_sample: 0\n", DistillMergeHuman, 0, 1, "default"},
		{"unknown mode", "distill:\n  merge: yolo\n", DistillMergeHuman, defaultAuditSample, 1, "default"},
		{"fractional sample", "distill:\n  audit_sample: 2.5\n", DistillMergeHuman, defaultAuditSample, 1, "default"},
		{"sample past the cap", "distill:\n  audit_sample: 1001\n", DistillMergeHuman, defaultAuditSample, 1, "default"},
		{"negative sample", "distill:\n  audit_sample: -1\n", DistillMergeHuman, defaultAuditSample, 1, "default"},
		{"sample at the cap", "distill:\n  audit_sample: 1000\n", DistillMergeHuman, 1000, 0, "default"},
	} {
		dir := writeDistillConfig(t, filepath.Join(root, strings.ReplaceAll(tc.name, " ", "-")), tc.body)
		cfg := resolveDistillGroupingConfig(dir, "")
		if cfg.Merge != tc.merge || cfg.AuditSample != tc.sample || len(cfg.Warnings) != tc.warnings ||
			!strings.HasSuffix(cfg.MergeSource, tc.mergeSource) {
			t.Errorf("%s: merge %s (%s), sample %d, warnings %v", tc.name, cfg.Merge, cfg.MergeSource, cfg.AuditSample, cfg.Warnings)
		}
	}
	global := writeDistillConfig(t, filepath.Join(root, "global"), "distill:\n  merge: auto\n")
	if cfg := resolveDistillGroupingConfig(filepath.Join(root, "empty"), global); cfg.Merge != DistillMergeAuto {
		t.Errorf("the global file's merge mode was not inherited: %s", cfg.Merge)
	}
}

func TestLabelChanges(t *testing.T) {
	held := &CitationAudit{Sampled: 1, Unsupported: 1}
	passed := &CitationAudit{Sampled: 1, Supported: 1}
	marked := "body\n" + auditHoldMarker + "\n"
	for _, tc := range []struct {
		name        string
		merge       string
		labels      []string
		body        string
		audit       *CitationAudit
		needsHuman  bool
		add, remove []string
	}{
		{"human mode keeps the gate", DistillMergeHuman, []string{LabelHumanGate, LabelDeweyDistill}, "", passed, false, nil, nil},
		{"human mode restores the gate", DistillMergeHuman, []string{LabelDeweyDistill}, "", passed, false, []string{LabelHumanGate}, nil},
		{"auto mode lifts the gate", DistillMergeAuto, []string{LabelHumanGate, LabelDeweyDistill}, "", passed, false, nil, []string{LabelHumanGate}},
		{"failed audit holds", DistillMergeAuto, []string{LabelDeweyDistill}, "", held, false, []string{LabelHold}, nil},
		{"already held", DistillMergeAuto, []string{LabelDeweyDistill, LabelHold}, marked, held, false, nil, nil},
		{"passing audit lifts its own hold", DistillMergeAuto, []string{LabelDeweyDistill, LabelHold}, marked, passed, false, nil, []string{LabelHold}},
		{"a person's hold stays", DistillMergeAuto, []string{LabelDeweyDistill, LabelHold}, "body", passed, false, nil, nil},
		{"no audit leaves the hold", DistillMergeAuto, []string{LabelDeweyDistill, LabelHold}, marked, nil, false, nil, nil},
		{"needs a human: auto holds", DistillMergeAuto, []string{LabelDeweyDistill}, "", nil, true, []string{LabelNeedsHumanResolution, LabelHold}, nil},
		{"needs a human keeps the audit's hold", DistillMergeAuto, []string{LabelDeweyDistill, LabelHold}, marked, passed, true, []string{LabelNeedsHumanResolution}, nil},
		{"needs a human: human mode", DistillMergeHuman, []string{LabelHumanGate, LabelDeweyDistill}, "", nil, true, []string{LabelNeedsHumanResolution}, nil},
		{"label restored", DistillMergeAuto, nil, "", nil, false, []string{LabelDeweyDistill}, nil},
	} {
		e := &gitEnv{merge: tc.merge}
		add, remove := e.labelChanges(prState{labels: tc.labels, body: tc.body}, tc.audit, tc.needsHuman)
		if !reflect.DeepEqual(add, tc.add) || !reflect.DeepEqual(remove, tc.remove) {
			t.Errorf("%s: add %v remove %v, want add %v remove %v", tc.name, add, remove, tc.add, tc.remove)
		}
	}
	if got := applyLabelChanges([]string{"b", LabelHumanGate}, []string{"a"}, []string{LabelHumanGate}); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("applyLabelChanges = %v", got)
	}
	human, auto := &gitEnv{merge: DistillMergeHuman}, &gitEnv{merge: DistillMergeAuto}
	if got := human.createLabels(nil); !reflect.DeepEqual(got, []string{LabelHumanGate, LabelDeweyDistill}) {
		t.Errorf("human create labels = %v", got)
	}
	if got := auto.createLabels(held); !reflect.DeepEqual(got, []string{LabelDeweyDistill, LabelHold}) {
		t.Errorf("auto held create labels = %v", got)
	}
}

func TestRenderReviewQueueBodyFor_Audit(t *testing.T) {
	a := ReviewQueueArticle{Title: "auth", Path: ".uf/dewey/compiled/auth.md", Audit: &CitationAudit{
		Model: "judge", Candidates: 9, Sampled: 4, Supported: 2, Partial: 1, Unsupported: 1,
		Findings: []AuditFinding{
			{Sentence: "Bob's fact.", IDs: []string{synthBob}, Verdict: AuditUnsupported, Why: "not in the learning"},
			{Sentence: "Carol's fact.", IDs: []string{synthCarol}, Verdict: AuditPartial},
		},
	}}
	auto := RenderReviewQueueBodyFor([]ReviewQueueArticle{a}, DistillMergeAuto)
	for _, want := range []string{
		"auto merge mode", "stay `tier: draft`",
		"**Citation audit** (`judge`): 4 of 9 new cited sentences judged: 2 supported, 1 partial, 1 unsupported",
		"- UNSUPPORTED: \"Bob's fact.\" [" + synthBob + "]: not in the learning",
		"- PARTIAL: \"Carol's fact.\"", "**Held**", auditHoldMarker,
	} {
		if !strings.Contains(auto, want) {
			t.Errorf("auto body missing %q:\n%s", want, auto)
		}
	}
	if strings.Contains(auto, "carries the `human-gate` label") {
		t.Error("the auto body claims the human gate")
	}
	a.Audit = &CitationAudit{Candidates: 2, Sampled: 2, Supported: 2}
	human := RenderReviewQueueBody([]ReviewQueueArticle{a})
	if !strings.Contains(human, "carries the `human-gate` label") || strings.Contains(human, auditHoldMarker) || strings.Contains(human, "**Held**") {
		t.Errorf("human body with a passing audit:\n%s", human)
	}
}

// End to end: in auto mode a new theme's PR opens without human-gate,
// and a failed audit opens it held, with the run recording the audit.
func TestManageRollingPRs_AutoMergeAudit(t *testing.T) {
	texts := synthTexts()
	for _, tc := range []struct {
		name   string
		reply  string
		labels []string
		holds  bool
	}{
		{"audit passes", `[{"item":1,"verdict":"SUPPORTED"}]`, []string{LabelDeweyDistill}, false},
		{"audit fails", `[{"item":1,"verdict":"UNSUPPORTED","why":"no"}]`, []string{LabelDeweyDistill, LabelHold}, true},
	} {
		vault := initRollingPRFixture(t, texts)
		gh := newFakeGH(t, 41)
		judge := &auditJudge{reply: tc.reply}
		results, err := ManageRollingPRs(context.Background(),
			RollingPROptions{Synthesizer: judge, Now: fixedNow, VaultDir: vault, GhRunner: gh, Merge: DistillMergeAuto, AuditSample: 4},
			RollingPRInput{Themes: []Theme{distillTestTheme("auth", "", synthAlice)}, Texts: texts})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(results) != 1 || results[0].State != RollingPRCreated || !reflect.DeepEqual(results[0].Labels, tc.labels) {
			t.Fatalf("%s: results = %+v", tc.name, results)
		}
		if results[0].Audit == nil || results[0].Audit.Holds() != tc.holds || len(judge.audits) != 1 {
			t.Errorf("%s: audit = %+v, judged %d times", tc.name, results[0].Audit, len(judge.audits))
		}
		args := strings.Join(gh.createArgs[0], " ")
		if strings.Contains(args, LabelHumanGate) || strings.Contains(args, LabelHold) != tc.holds {
			t.Errorf("%s: create args = %s", tc.name, args)
		}
		if !strings.Contains(gh.createBodies[0], "**Citation audit**") || strings.Contains(gh.createBodies[0], auditHoldMarker) != tc.holds {
			t.Errorf("%s: body:\n%s", tc.name, gh.createBodies[0])
		}
	}
}

// In human mode (the default) the audit still runs and reports, and the
// PR keeps human-gate.
func TestManageRollingPRs_HumanModeAudits(t *testing.T) {
	texts := synthTexts()
	vault := initRollingPRFixture(t, texts)
	gh := newFakeGH(t, 51)
	results, err := ManageRollingPRs(context.Background(),
		RollingPROptions{Synthesizer: &auditJudge{reply: `[{"item":1,"verdict":"SUPPORTED"}]`}, Now: fixedNow, VaultDir: vault, GhRunner: gh, AuditSample: 4},
		RollingPRInput{Themes: []Theme{distillTestTheme("auth", "", synthAlice)}, Texts: texts})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(results[0].Labels, []string{LabelHumanGate, LabelDeweyDistill}) || results[0].Audit == nil || results[0].Audit.Supported != 1 {
		t.Errorf("result = %+v", results[0])
	}
}

func TestLearningText(t *testing.T) {
	dir := t.TempDir()
	if err := writeFileInVault(dir, filepath.Join(deweyWorkspaceDir, "learnings", synthOld+".md"), "old learning text"); err != nil {
		t.Fatal(err)
	}
	e := &gitEnv{dir: dir}
	text := e.learningText(map[string]string{synthAlice: "alice"})
	if got, ok := text(synthAlice); !ok || got != "alice" {
		t.Errorf("source lookup = %q, %v", got, ok)
	}
	if got, ok := text(synthOld); !ok || got != "old learning text" {
		t.Errorf("vault lookup = %q, %v", got, ok)
	}
	for _, id := range []string{"", "missing", "../" + synthOld, "a/b"} {
		if _, ok := text(id); ok {
			t.Errorf("lookup of %q succeeded", id)
		}
	}
}

// Switching an existing human-mode PR to auto mode: the update lifts
// human-gate, and a failed audit on the new text holds it; a later
// passing audit lifts only the hold it placed.
func TestManageRollingPRs_AutoMergeUpdatesLabels(t *testing.T) {
	texts := map[string]string{synthAlice: synthTexts()[synthAlice]}
	vault := initRollingPRFixture(t, texts)
	if _, err := ManageRollingPRs(context.Background(),
		RollingPROptions{Synthesizer: testSynth{}, Now: fixedNow, VaultDir: vault, GhRunner: newFakeGH(t, 11)},
		RollingPRInput{Themes: []Theme{distillTestTheme("auth", "", synthAlice)}, Texts: texts}); err != nil {
		t.Fatalf("first run: %v", err)
	}
	branch := AssignThemeBranches([]string{"auth"})["auth"]
	all := synthTexts()

	run := func(gh *fakeGH, reply string, members ...string) RollingPRResult {
		t.Helper()
		in := map[string]string{}
		for _, m := range members {
			in[m] = all[m]
		}
		gh.listResponses = [][]OpenDistillPR{{{Number: 11, HeadRefName: branch}}}
		results, err := ManageRollingPRs(context.Background(),
			RollingPROptions{Synthesizer: &auditJudge{reply: reply}, Now: fixedNow, VaultDir: vault, GhRunner: gh,
				Merge: DistillMergeAuto, AuditSample: 4},
			RollingPRInput{Themes: []Theme{distillTestTheme("auth", "", members...)}, Texts: in})
		if err != nil || len(results) != 1 {
			t.Fatalf("run: %v, %+v", err, results)
		}
		return results[0]
	}

	gh2 := newFakeGH(t, 20)
	r := run(gh2, `[{"item":1,"verdict":"UNSUPPORTED","why":"no"}]`, synthAlice, synthBob)
	if r.State != RollingPRUpdated || !reflect.DeepEqual(gh2.editRemoved[11], []string{LabelHumanGate}) ||
		!slices.Contains(gh2.editLabels[11], LabelHold) || !reflect.DeepEqual(r.Labels, []string{LabelDeweyDistill, LabelHold}) {
		t.Fatalf("held update: state %s, removed %v, added %v, labels %v", r.State, gh2.editRemoved[11], gh2.editLabels[11], r.Labels)
	}
	if !strings.Contains(gh2.editBodies[11], auditHoldMarker) {
		t.Errorf("a held body lacks the audit marker:\n%s", gh2.editBodies[11])
	}

	gh3 := newFakeGH(t, 30)
	gh3.prLabels = map[int][]string{11: {LabelDeweyDistill, LabelHold}}
	gh3.viewBodies = map[int]string{11: gh2.editBodies[11]}
	r = run(gh3, `[{"item":1,"verdict":"SUPPORTED"}]`, synthAlice, synthBob, synthCarol)
	if !reflect.DeepEqual(gh3.editRemoved[11], []string{LabelHold}) || !reflect.DeepEqual(r.Labels, []string{LabelDeweyDistill}) {
		t.Errorf("passing update: removed %v, labels %v; want the audit's hold lifted", gh3.editRemoved[11], r.Labels)
	}
}
