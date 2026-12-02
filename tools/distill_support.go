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

// sentenceSplitter accumulates one block's sentences and the citations
// attached to them.
type sentenceSplitter struct {
	units []supportUnit
	buf   strings.Builder
	ids   []string
}

// close ends the current sentence, keeping it when it has text or a
// citation.
func (s *sentenceSplitter) close() {
	text := strings.Join(strings.Fields(s.buf.String()), " ")
	if text != "" || len(s.ids) > 0 {
		s.units = append(s.units, supportUnit{text: text, ids: s.ids})
	}
	s.buf.Reset()
	s.ids = nil
}

// cite attaches a citation to the sentence it ends: the current one, or,
// for "fact. [id]", the sentence just closed.
func (s *sentenceSplitter) cite(ids []string) {
	if strings.TrimSpace(s.buf.String()) == "" && len(s.units) > 0 && len(s.ids) == 0 {
		last := &s.units[len(s.units)-1]
		last.ids = appendUnique(last.ids, ids...)
		return
	}
	s.ids = appendUnique(s.ids, ids...)
}

// splitBlockSentences splits one block into sentences, attaching each
// citation to the sentence it ends.
func splitBlockSentences(block string) []supportUnit {
	var s sentenceSplitter
	inCode := false
	for i := 0; i < len(block); i++ {
		c := block[i]
		if c == '`' {
			inCode = !inCode
		} else if !inCode {
			if end, ids := citationAt(block, i); ids != nil {
				s.cite(ids)
				i = end
				continue
			}
		}
		s.buf.WriteByte(c)
		if !inCode && strings.IndexByte(".!?", c) >= 0 && sentenceEndsAt(block, i, s.buf.String()) {
			s.close()
		}
	}
	s.close()
	return s.units
}

// citationAt returns the end of the citation bracket opening at block[i]
// and the identities it cites, or nil when no citation opens there.
func citationAt(block string, i int) (int, []string) {
	if block[i] != '[' {
		return i, nil
	}
	end := matchingBracket(block, i)
	if end < 0 {
		return i, nil
	}
	return end, citedIdentities(block[i+1 : end])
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

// tokenSet collects a sentence's tokens, each label once.
type tokenSet struct {
	tokens []supportToken
	seen   map[string]bool
}

// addAlt records a token matched when every pattern of any alternative
// matches the source.
func (ts *tokenSet) addAlt(label string, alternatives ...[]*regexp.Regexp) {
	if ts.seen[label] {
		return
	}
	ts.seen[label] = true
	ts.tokens = append(ts.tokens, supportToken{label: label, alternatives: alternatives})
}

// add records a token matched by any one of patterns.
func (ts *tokenSet) add(label string, patterns ...*regexp.Regexp) {
	alts := make([][]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		alts = append(alts, []*regexp.Regexp{p})
	}
	ts.addAlt(label, alts...)
}

// tokenExtractor records one kind of token from text and returns text
// with those tokens removed, so later extractors do not see them again.
type tokenExtractor func(ts *tokenSet, text string) string

// supportTokens extracts a sentence's distinctive facts: issue and PR
// references, backticked identifiers, ISO dates, requirement codes
// (FR-012, RD-FR-026), commit SHAs, versions, and numbers of two or more
// digits other than years. Prose words are not checked; a paraphrase is
// fine, a borrowed number is not. Extraction order matters: each kind is
// removed before the next looks, so "#860" is not also the number 860.
func supportTokens(sentence string) []supportToken {
	ts := &tokenSet{seen: make(map[string]bool)}
	text := normalizeDigitSeparators(supportURLRe.ReplaceAllString(sentence, " "))
	for _, extract := range []tokenExtractor{
		extractIdentifiers, extractIssueRefs, extractDates, extractCodes, extractSHAs, extractVersions, extractNumbers,
	} {
		text = extract(ts, text)
	}
	return ts.tokens
}

// extractIdentifiers records backticked identifiers. A span with no
// identifier in it ("`[74,78]`", "`1200`") stays in the text, so its
// figures are checked as numbers.
func extractIdentifiers(ts *tokenSet, text string) string {
	return supportBacktickRe.ReplaceAllStringFunc(text, func(m string) string {
		inner := m[1 : len(m)-1]
		id := normalizeIdentifier(inner)
		if id == "" {
			return " " + inner + " "
		}
		ts.addAlt("`"+id+"`", identifierAlternatives(id)...)
		return " "
	})
}

func extractIssueRefs(ts *tokenSet, text string) string {
	for _, m := range supportIssueRe.FindAllStringSubmatch(text, -1) {
		ts.add("#"+m[1], regexp.MustCompile(`(^|[^0-9])`+m[1]+`([^0-9]|$)`))
	}
	return supportIssueRe.ReplaceAllString(text, " ")
}

// extractDates records ISO dates, which a source may also state through
// a learning identity's timestamp (20261029T…).
func extractDates(ts *tokenSet, text string) string {
	for _, m := range supportDateRe.FindAllStringSubmatch(text, -1) {
		ts.add(m[0], regexp.MustCompile(regexp.QuoteMeta(m[0])), regexp.MustCompile(m[1]+m[2]+m[3]))
	}
	return supportDateRe.ReplaceAllString(text, " ")
}

func extractCodes(ts *tokenSet, text string) string {
	for _, m := range supportCodeRe.FindAllString(text, -1) {
		ts.add(m, regexp.MustCompile(`(^|[^A-Za-z0-9-])`+regexp.QuoteMeta(m)+`([^0-9]|$)`))
	}
	return supportCodeRe.ReplaceAllString(text, " ")
}

// extractSHAs records hex runs that mix letters and digits, so a plain
// number or word is not read as a commit.
func extractSHAs(ts *tokenSet, text string) string {
	for _, m := range supportSHARe.FindAllString(text, -1) {
		if strings.ContainsAny(m, "abcdef") && strings.ContainsAny(m, "0123456789") {
			ts.add(m, regexp.MustCompile(regexp.QuoteMeta(m)))
		}
	}
	return supportSHARe.ReplaceAllString(text, " ")
}

func extractVersions(ts *tokenSet, text string) string {
	for _, m := range supportVersionRe.FindAllString(text, -1) {
		v := strings.TrimPrefix(m, "v")
		ts.add(m, regexp.MustCompile(`(^|[^0-9.])v?`+regexp.QuoteMeta(v)+`([^0-9]|$)`))
	}
	return supportVersionRe.ReplaceAllString(text, " ")
}

// extractNumbers records figures of two or more digits, skipping years:
// dates are paraphrased too freely to pin.
func extractNumbers(ts *tokenSet, text string) string {
	for _, sub := range supportNumberRe.FindAllStringSubmatch(text, -1) {
		n := strings.ReplaceAll(sub[1], ",", "")
		if len(n) == 4 && (strings.HasPrefix(n, "19") || strings.HasPrefix(n, "20")) {
			continue
		}
		ts.add(sub[1], regexp.MustCompile(`(^|[^0-9])`+n+`([^0-9]|$)`))
	}
	return text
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
