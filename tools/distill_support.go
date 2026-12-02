package tools

import (
	"fmt"
	"regexp"
	"strings"
)

// Citation support check (#343). Membership verification only proves a
// cited identity belongs to the theme; this check proves the cited
// learning states the sentence's specific facts. It is deterministic and
// token-based, so it catches the measurable failure — a sentence whose
// issue numbers, identifiers, dates, or figures appear in none of the
// learnings it cites — without a second model call.
//
// The unit is the sentence (#344): a bracketed citation covers only the
// sentence it ends. A cited sentence's tokens must appear in a learning
// it cites. An uncited sentence's tokens must appear in the existing
// article, because uncited text is, by the prompt's contract, text carried
// forward from it; a new fact without a citation fails.

// supportUnit is one sentence of a synthesized body with the identities
// its citation names (none for an uncited sentence).
type supportUnit struct {
	text string
	ids  []string
}

// maxSupportProblems bounds the problems one check reports, so a badly
// broken article does not produce an unbounded repair prompt or reason.
const maxSupportProblems = 20

// checkCitationSupport returns one problem line per sentence of body whose
// distinctive tokens its citations (or, for an uncited sentence, the
// existing article baseBody) do not contain. sources maps a learning
// identity to its text; a cited identity with no text (an older source
// the run did not load) is checked against baseBody instead, where the
// facts it supports were carried from.
func checkCitationSupport(body, baseBody string, sources map[string]string) []string {
	var problems []string
	for _, u := range splitSupportUnits(body) {
		tokens := supportTokens(u.text)
		if len(tokens) == 0 {
			continue
		}
		var src strings.Builder
		if len(u.ids) == 0 {
			src.WriteString(baseBody)
		}
		for _, id := range u.ids {
			text, ok := sources[id]
			if !ok {
				text = baseBody
			}
			src.WriteString(text)
			src.WriteString("\n")
			src.WriteString(id) // a learning's timestamp dates it
			src.WriteString("\n")
		}
		haystack := normalizeSupportSource(src.String())
		var missing []string
		for _, t := range tokens {
			if !t.foundIn(haystack) {
				missing = append(missing, t.label)
			}
		}
		if len(missing) == 0 {
			continue
		}
		if len(u.ids) == 0 {
			problems = append(problems, fmt.Sprintf("%q has no citation, but the existing article does not mention %s: cite the new learning it comes from, in this sentence",
				supportSnippet(u.text), strings.Join(missing, ", ")))
		} else {
			problems = append(problems, fmt.Sprintf("%q cites [%s], but none of those learnings mentions %s: cite the learning that states it, or move text from the existing article into its own uncited sentence",
				supportSnippet(u.text), strings.Join(u.ids, ", "), strings.Join(missing, ", ")))
		}
		if len(problems) == maxSupportProblems {
			break
		}
	}
	return problems
}

// splitSupportUnits splits body into sentences with their citations.
// Headings and fenced code blocks are skipped; each paragraph, list item,
// and table row is split on its own, so a citation never reaches across
// one. A citation attaches to the sentence it ends: "fact [id]." and
// "fact. [id]" both cite "fact".
func splitSupportUnits(body string) []supportUnit {
	var units []supportUnit
	for _, block := range supportBlocks(body) {
		units = append(units, splitBlockSentences(block)...)
	}
	return units
}

var listItemStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s`)

// supportBlocks returns body's paragraphs, list items, and table rows,
// each joined onto one line, without headings or fenced code.
func supportBlocks(body string) []string {
	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, " "))
			cur = nil
		}
	}
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			flush()
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		switch {
		case trimmed == "":
			flush()
		case strings.HasPrefix(trimmed, "#"):
			flush()
		case strings.HasPrefix(trimmed, "|"):
			flush()
			blocks = append(blocks, trimmed)
		case listItemStart.MatchString(line):
			flush()
			cur = append(cur, trimmed)
		default:
			cur = append(cur, trimmed)
		}
	}
	flush()
	return blocks
}

// sentenceAbbreviations end in a period without ending a sentence.
var sentenceAbbreviations = map[string]bool{
	"e.g.": true, "i.e.": true, "vs.": true, "etc.": true, "cf.": true, "no.": true, "approx.": true,
}

// splitBlockSentences splits one block into sentences, attaching each
// citation to the sentence it ends.
func splitBlockSentences(block string) []supportUnit {
	var units []supportUnit
	var buf strings.Builder
	var ids []string
	closeSentence := func() {
		text := strings.Join(strings.Fields(buf.String()), " ")
		if text != "" || len(ids) > 0 {
			units = append(units, supportUnit{text: text, ids: ids})
		}
		buf.Reset()
		ids = nil
	}
	inCode := false
	for i := 0; i < len(block); i++ {
		c := block[i]
		if c == '`' {
			inCode = !inCode
			buf.WriteByte(c)
			continue
		}
		if !inCode && c == '[' {
			if end := matchingBracket(block, i); end >= 0 {
				cited := citedIdentities(block[i+1 : end])
				if cited != nil {
					if strings.TrimSpace(buf.String()) == "" && len(units) > 0 && len(ids) == 0 {
						// "fact. [id]": the citation ends the sentence just closed.
						last := &units[len(units)-1]
						last.ids = appendUnique(last.ids, cited...)
					} else {
						ids = appendUnique(ids, cited...)
					}
					i = end
					continue
				}
			}
		}
		buf.WriteByte(c)
		if !inCode && (c == '.' || c == '!' || c == '?') && sentenceEndsAt(block, i, buf.String()) {
			closeSentence()
		}
	}
	closeSentence()
	return units
}

// citedIdentities returns the identities a bracket group cites, or nil
// when the group is not a citation (prose, a link label, "[71-75]").
func citedIdentities(group string) []string {
	ids := citationIdentities([]string{group})
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		if !looksLikeCitation(id) {
			return nil
		}
	}
	return ids
}

// sentenceEndsAt reports whether the punctuation at block[i] ends a
// sentence: it is followed by whitespace or the end of the block (or a
// closing quote or parenthesis and then whitespace), and the word it ends
// is not an abbreviation.
func sentenceEndsAt(block string, i int, sentence string) bool {
	j := i + 1
	for j < len(block) && strings.ContainsRune(`"')*_`, rune(block[j])) {
		j++
	}
	if j < len(block) && block[j] != ' ' && block[j] != '[' {
		return false // "1.5", "v3.14.0", "a.b": not a sentence end
	}
	fields := strings.Fields(sentence)
	if len(fields) > 0 && sentenceAbbreviations[strings.ToLower(fields[len(fields)-1])] {
		return false
	}
	return true
}

func appendUnique(list []string, items ...string) []string {
	for _, it := range items {
		dup := false
		for _, have := range list {
			if have == it {
				dup = true
				break
			}
		}
		if !dup {
			list = append(list, it)
		}
	}
	return list
}

// supportToken is one distinctive fact in a sentence: its label as shown
// to the model and its alternative matchers. A source supports the token
// when every pattern of any one alternative matches it.
type supportToken struct {
	label        string
	alternatives [][]*regexp.Regexp
}

func (t supportToken) foundIn(haystack string) bool {
	for _, all := range t.alternatives {
		ok := true
		for _, p := range all {
			if !p.MatchString(haystack) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

var (
	supportURLRe      = regexp.MustCompile(`https?://\S+`)
	supportBacktickRe = regexp.MustCompile("`([^`]+)`")
	supportIssueRe    = regexp.MustCompile(`(?:[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)?#(\d+)\b`)
	supportDateRe     = regexp.MustCompile(`\b(20\d\d)-(\d\d)-(\d\d)\b`)
	supportVersionRe  = regexp.MustCompile(`\bv?\d+(?:\.\d+){1,3}\b`)
	supportCodeRe     = regexp.MustCompile(`\b[A-Z]{1,5}(?:-[A-Z]{1,5})*-\d{1,4}\b`)
	supportSHARe      = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
	// supportNumberRe matches a figure not glued to a word, identifier, or
	// version on its left; a unit may follow ("600s", "42-line").
	supportNumberRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.\-/#])(\d{1,3}(?:,\d{3})+|\d{2,})`)
)

// supportTokens extracts a sentence's distinctive facts: issue and PR
// references, backticked identifiers, ISO dates, requirement codes
// (FR-012, RD-FR-026), commit SHAs, versions, and numbers of two or more
// digits other than years. Prose words are not checked; a
// paraphrase is fine, a borrowed number is not.
func supportTokens(sentence string) []supportToken {
	text := normalizeDigitSeparators(supportURLRe.ReplaceAllString(sentence, " "))
	var tokens []supportToken
	seen := make(map[string]bool)
	addAlt := func(label string, alternatives ...[]*regexp.Regexp) {
		if !seen[label] {
			seen[label] = true
			tokens = append(tokens, supportToken{label: label, alternatives: alternatives})
		}
	}
	add := func(label string, patterns ...*regexp.Regexp) {
		alts := make([][]*regexp.Regexp, 0, len(patterns))
		for _, p := range patterns {
			alts = append(alts, []*regexp.Regexp{p})
		}
		addAlt(label, alts...)
	}
	for _, m := range supportBacktickRe.FindAllStringSubmatch(text, -1) {
		if id := normalizeIdentifier(m[1]); id != "" {
			addAlt("`"+id+"`", identifierAlternatives(id)...)
		}
	}
	// An identifier span is consumed; a span with no identifier in it
	// ("`[74,78]`", "`1200`") stays, so its figures are checked as numbers.
	text = supportBacktickRe.ReplaceAllStringFunc(text, func(m string) string {
		if normalizeIdentifier(m[1:len(m)-1]) != "" {
			return " "
		}
		return " " + m[1:len(m)-1] + " "
	})
	for _, m := range supportIssueRe.FindAllStringSubmatch(text, -1) {
		add("#"+m[1], regexp.MustCompile(`(^|[^0-9])`+m[1]+`([^0-9]|$)`))
	}
	text = supportIssueRe.ReplaceAllString(text, " ")
	for _, m := range supportDateRe.FindAllStringSubmatch(text, -1) {
		add(m[0], regexp.MustCompile(regexp.QuoteMeta(m[0])), regexp.MustCompile(m[1]+m[2]+m[3]))
	}
	text = supportDateRe.ReplaceAllString(text, " ")
	for _, m := range supportCodeRe.FindAllString(text, -1) {
		add(m, regexp.MustCompile(`(^|[^A-Za-z0-9-])`+regexp.QuoteMeta(m)+`([^0-9]|$)`))
	}
	text = supportCodeRe.ReplaceAllString(text, " ")
	for _, m := range supportSHARe.FindAllString(text, -1) {
		if strings.ContainsAny(m, "abcdef") && strings.ContainsAny(m, "0123456789") {
			add(m, regexp.MustCompile(regexp.QuoteMeta(m)))
		}
	}
	text = supportSHARe.ReplaceAllString(text, " ")
	for _, m := range supportVersionRe.FindAllString(text, -1) {
		v := strings.TrimPrefix(m, "v")
		add(m, regexp.MustCompile(`(^|[^0-9.])v?`+regexp.QuoteMeta(v)+`([^0-9]|$)`))
	}
	text = supportVersionRe.ReplaceAllString(text, " ")
	for _, sub := range supportNumberRe.FindAllStringSubmatch(text, -1) {
		m := sub[1]
		n := strings.ReplaceAll(m, ",", "")
		if len(n) == 4 && (strings.HasPrefix(n, "19") || strings.HasPrefix(n, "20")) {
			continue // a year: dates are paraphrased too freely to pin
		}
		add(m, regexp.MustCompile(`(^|[^0-9])`+n+`([^0-9]|$)`))
	}
	return tokens
}

// identifierAlternatives matches an identifier literally, or by its
// parts: a source that writes "FR-001..FR-010" supports `FR-001..010`,
// and one naming each segment supports a path. Parts shorter than three
// characters are too common to count, so an identifier with fewer than
// two longer parts is matched literally only.
func identifierAlternatives(id string) [][]*regexp.Regexp {
	alts := [][]*regexp.Regexp{{regexp.MustCompile(regexp.QuoteMeta(id))}}
	var parts []*regexp.Regexp
	for _, p := range identifierSplitRe.Split(id, -1) {
		if len(p) >= 3 {
			parts = append(parts, regexp.MustCompile(`(?:^|[^A-Za-z0-9])`+regexp.QuoteMeta(p)+`(?:[^A-Za-z0-9]|$)`))
		}
	}
	if len(parts) >= 2 {
		alts = append(alts, parts)
	}
	return alts
}

var identifierSplitRe = regexp.MustCompile(`[^A-Za-z0-9]+`)

// normalizeIdentifier trims what a backticked span may wrap around an
// identifier (a trailing call, slash, or punctuation) and returns "" for
// spans that are prose or code rather than one identifier.
func normalizeIdentifier(span string) string {
	s := strings.TrimSpace(span)
	if s == "" || strings.ContainsAny(s, " \t") || len(s) > 80 || !strings.ContainsFunc(s, isASCIILetter) {
		return ""
	}
	s = lineRefSuffixRe.ReplaceAllString(s, "") // "index.ts:381,387" names index.ts
	s = strings.TrimSuffix(s, "()")
	s = strings.TrimRight(s, "/.,:;")
	s = strings.TrimLeft(s, "/")
	if len(s) < 2 {
		return ""
	}
	return s
}

// normalizeSupportSource drops digit separators from numbers so "1,612"
// or "1_612" in a source matches "1612" in a sentence and the reverse.
func normalizeSupportSource(s string) string {
	s = normalizeDigitSeparators(s)
	return supportThousandsRe.ReplaceAllStringFunc(s, func(m string) string { return strings.ReplaceAll(m, ",", "") })
}

// normalizeDigitSeparators removes underscores between digits
// ("1_200_000" → "1200000").
func normalizeDigitSeparators(s string) string {
	for {
		next := digitUnderscoreRe.ReplaceAllString(s, "$1$2")
		if next == s {
			return s
		}
		s = next
	}
}

var (
	digitUnderscoreRe = regexp.MustCompile(`(\d)_(\d)`)
	lineRefSuffixRe   = regexp.MustCompile(`:\d[\d,\-–]*$`)
)

func isASCIILetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }

var supportThousandsRe = regexp.MustCompile(`\b\d{1,3}(?:,\d{3})+\b`)

// supportSnippet shortens a sentence for a problem line.
func supportSnippet(s string) string {
	const max = 120
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !isRuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }
