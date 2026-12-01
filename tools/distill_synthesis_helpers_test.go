package tools

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// fixedNow pins compiled_at on synthesized articles in tests.
func fixedNow() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }

// testSynth is a deterministic llm.Synthesizer for distill tests. By
// default it echoes the prompt's existing article and adds one cited
// line per new learning (echoSynthesis); out replaces the output and
// err fails the call.
type testSynth struct {
	out string
	err error
}

func (s testSynth) Synthesize(_ context.Context, prompt string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	if s.out != "" {
		return s.out, nil
	}
	return echoSynthesis(prompt), nil
}

func (testSynth) Available() bool { return true }

func (testSynth) ModelID() string { return "test-model" }

var learningTagPattern = regexp.MustCompile(`(?s)<learning id="([^"]+)"[^>]*>\n(.*?)\n</learning>`)

// echoSynthesis keeps the prompt's existing article body and appends
// "- <first line> [<id>]" for each new learning: a stand-in for a model
// that carries everything forward and cites every new learning.
func echoSynthesis(prompt string) string {
	var sb strings.Builder
	if _, rest, ok := strings.Cut(prompt, "<existing-article>\n"); ok {
		existing, _, _ := strings.Cut(rest, "\n</existing-article>")
		sb.WriteString(existing)
		sb.WriteString("\n\n")
	}
	for _, m := range learningTagPattern.FindAllStringSubmatch(prompt, -1) {
		first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(m[2]), "\n", 2)[0])
		first = strings.TrimLeft(first, "#- ")
		sb.WriteString("- " + first + " [" + m[1] + "]\n")
	}
	return sb.String()
}

// citesInBody reports whether article's body (frontmatter excluded)
// cites id as a well-formed bracketed citation (FR-012): "[<id>]" not
// glued to a neighbouring word or bracket, so an id in the sources list,
// in a longer identity, or in a run of brackets does not count.
func citesInBody(article, id string) bool {
	pattern := `(^|[^\w\[\]-])\[` + regexp.QuoteMeta(id) + `\]($|[^\w\[\]-])`
	return regexp.MustCompile(pattern).MatchString(bodyAfterFrontmatter(article))
}
