package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/unbound-force/dewey/v3/llm"
)

// The citation audit (#357) is the machine gate that lets distill PRs
// merge without a person. The support check (#343) proves each cited
// sentence's concrete tokens appear in a learning it cites, but a
// sentence can keep every token and still misstate the learning (a
// reversed "as #801 did"). The audit asks a judge, blind to the rest of
// the article, whether each of a sample of new cited sentences says what
// its learnings say. Its rates are the distill loop's health metric; an
// unsupported verdict, or an audit that could not run, holds the PR.

// Audit verdicts, as the judge returns them.
const (
	AuditSupported   = "SUPPORTED"
	AuditPartial     = "PARTIAL"
	AuditUnsupported = "UNSUPPORTED"
)

// LabelHold keeps tooling from merging a PR (gh-hud's hold_label). A
// distill PR whose citation audit fails carries it until a later run's
// audit passes.
const LabelHold = "hold"

// auditHoldMarker marks a PR body whose hold label the audit added, so a
// later passing audit removes only a hold it placed, never a person's.
const auditHoldMarker = "<!-- dewey-distill: audit-hold -->"

// maxAuditSourceChars bounds each learning's text in the judge prompt.
const maxAuditSourceChars = 6000

// CitationAudit is one theme's audit result.
type CitationAudit struct {
	// Model is the judging model.
	Model string `json:"model,omitempty"`
	// Candidates counts the new or revised cited sentences the article
	// has; Sampled is how many of them the judge saw.
	Candidates int `json:"candidates"`
	Sampled    int `json:"sampled"`
	// Supported, Partial and Unsupported count the verdicts.
	Supported   int `json:"supported"`
	Partial     int `json:"partial"`
	Unsupported int `json:"unsupported"`
	// Findings lists every verdict other than SUPPORTED.
	Findings []AuditFinding `json:"findings,omitempty"`
	// Error says why the audit could not judge the sample; an audit with
	// an error holds the PR.
	Error string `json:"error,omitempty"`
}

// AuditFinding is one partial or unsupported verdict.
type AuditFinding struct {
	Sentence string   `json:"sentence"`
	IDs      []string `json:"ids"`
	Verdict  string   `json:"verdict"`
	Why      string   `json:"why,omitempty"`
}

// Holds reports whether the audit keeps the PR from merging: a sentence
// its citations do not support, or an audit that did not run to the end.
func (a *CitationAudit) Holds() bool {
	return a != nil && (a.Unsupported > 0 || a.Error != "")
}

// Summary renders the audit's counts for the PR body.
func (a *CitationAudit) Summary() string {
	if a == nil {
		return ""
	}
	if a.Error != "" {
		return "could not run: " + a.Error
	}
	return fmt.Sprintf("%d of %d new cited sentences judged: %d supported, %d partial, %d unsupported",
		a.Sampled, a.Candidates, a.Supported, a.Partial, a.Unsupported)
}

// newCitedUnits returns the body's cited sentences that the base article
// does not already contain: the text this run wrote.
func newCitedUnits(baseBody, body string) []supportUnit {
	known := make(map[string]bool)
	for _, u := range splitSupportUnits(baseBody) {
		known[u.text] = true
	}
	var units []supportUnit
	for _, u := range splitSupportUnits(body) {
		if len(u.ids) > 0 && u.text != "" && !known[u.text] {
			units = append(units, u)
		}
	}
	return units
}

// sampleUnits picks n units, the same ones for the same article: each
// unit's rank is a hash of the seed and its text. The sample keeps the
// article's order.
func sampleUnits(units []supportUnit, n int, seed string) []supportUnit {
	if n >= len(units) {
		return units
	}
	type ranked struct {
		i    int
		rank string
	}
	r := make([]ranked, len(units))
	for i, u := range units {
		sum := sha256.Sum256([]byte(seed + "\x00" + u.text))
		r[i] = ranked{i, hex.EncodeToString(sum[:])}
	}
	sort.Slice(r, func(a, b int) bool { return r[a].rank < r[b].rank })
	keep := make([]int, n)
	for k := range keep {
		keep[k] = r[k].i
	}
	sort.Ints(keep)
	out := make([]supportUnit, n)
	for k, i := range keep {
		out[k] = units[i]
	}
	return out
}

// buildAuditPrompt asks the judge for one verdict per sampled sentence,
// showing each sentence only with the learnings its bracket cites.
func buildAuditPrompt(units []supportUnit, text func(id string) (string, bool)) string {
	var sb strings.Builder
	sb.WriteString(`You are auditing citations in a knowledge-base article. Each item below is one sentence and the full text of the learnings its citation bracket names.

For each item, judge whether the sentence's factual claims are supported by the learnings shown for it. You may combine the learnings shown for one item, but use nothing else.
- SUPPORTED: every concrete claim (numbers, issue and PR references, names, versions, dates, causes, recommendations) is stated in or directly follows from the learnings.
- PARTIAL: the core claim is supported, but a detail is missing, overstated, or slightly wrong.
- UNSUPPORTED: the main claim is not in the learnings, or contradicts them (for example, the sentence says something happened that the learning says did not).

Reply with only a JSON array, one object per item, in order:
[{"item": 1, "verdict": "SUPPORTED|PARTIAL|UNSUPPORTED", "why": "for PARTIAL or UNSUPPORTED: what is missing or wrong, quoting the learning"}]

`)
	for i, u := range units {
		fmt.Fprintf(&sb, "## Item %d\nSentence: %s\n", i+1, u.text)
		for _, id := range u.ids {
			t, ok := text(id)
			if !ok {
				t = "(this learning's text is not available)"
			}
			if len(t) > maxAuditSourceChars {
				t = truncateUTF8(t, maxAuditSourceChars) + " …"
			}
			fmt.Fprintf(&sb, "### Learning %s\n%s\n", id, strings.TrimSpace(t))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// truncateUTF8 cuts s to at most n bytes without splitting a rune.
func truncateUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && n < len(s) && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}

// auditVerdict is one element of the judge's reply.
type auditVerdict struct {
	Item    int    `json:"item"`
	Verdict string `json:"verdict"`
	Why     string `json:"why"`
}

// parseAuditVerdicts reads the judge's JSON array, which must hold one
// known verdict for each of the n items.
func parseAuditVerdicts(raw string, n int) ([]auditVerdict, error) {
	start, end := strings.Index(raw, "["), strings.LastIndex(raw, "]")
	if start < 0 || end < start {
		return nil, fmt.Errorf("the judge's reply has no JSON array")
	}
	var got []auditVerdict
	if err := json.Unmarshal([]byte(raw[start:end+1]), &got); err != nil {
		return nil, fmt.Errorf("the judge's reply is not a verdict array: %v", err)
	}
	byItem := make([]auditVerdict, n)
	seen := make([]bool, n)
	for _, v := range got {
		v.Verdict = strings.ToUpper(strings.TrimSpace(v.Verdict))
		if v.Item < 1 || v.Item > n || seen[v.Item-1] {
			return nil, fmt.Errorf("the judge's reply names item %d, outside 1..%d or twice", v.Item, n)
		}
		switch v.Verdict {
		case AuditSupported, AuditPartial, AuditUnsupported:
		default:
			return nil, fmt.Errorf("the judge's verdict %q for item %d is not one of SUPPORTED, PARTIAL, UNSUPPORTED", v.Verdict, v.Item)
		}
		seen[v.Item-1], byItem[v.Item-1] = true, v
	}
	for i, ok := range seen {
		if !ok {
			return nil, fmt.Errorf("the judge's reply has no verdict for item %d", i+1)
		}
	}
	return byItem, nil
}

// auditCitations judges a sample of the new cited sentences in body, the
// article this run wrote over baseBody. It returns nil when there is
// nothing to judge (the audit is off, or the run wrote no new cited
// sentence). A judge or parse failure is recorded in the result, which
// then holds the PR.
func auditCitations(ctx context.Context, synth llm.Synthesizer, baseBody, body string, sample int, seed string, text func(id string) (string, bool)) *CitationAudit {
	if sample <= 0 {
		return nil
	}
	units := newCitedUnits(baseBody, body)
	if len(units) == 0 {
		return nil
	}
	picked := sampleUnits(units, sample, seed)
	audit := &CitationAudit{Candidates: len(units), Sampled: len(picked)}
	if synth == nil {
		audit.Error = "no synthesis provider is configured to judge it"
		return audit
	}
	audit.Model = synth.ModelID()
	raw, err := synth.Synthesize(ctx, buildAuditPrompt(picked, text))
	if err != nil {
		audit.Error = "the judge call failed: " + err.Error()
		return audit
	}
	verdicts, err := parseAuditVerdicts(raw, len(picked))
	if err != nil {
		audit.Error = err.Error()
		return audit
	}
	for i, v := range verdicts {
		switch v.Verdict {
		case AuditSupported:
			audit.Supported++
			continue
		case AuditPartial:
			audit.Partial++
		case AuditUnsupported:
			audit.Unsupported++
		}
		audit.Findings = append(audit.Findings, AuditFinding{
			Sentence: picked[i].text, IDs: picked[i].ids, Verdict: v.Verdict, Why: strings.TrimSpace(v.Why),
		})
	}
	return audit
}
