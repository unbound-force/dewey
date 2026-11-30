package tools

import "sort"

// DeferredTheme is a new theme held back because it had fewer members
// than distill.min_theme_size. It opens no rolling PR; its learnings stay
// uncited, so the next run's scope includes them again, where they can
// join an article or reach the minimum together with newer learnings.
type DeferredTheme struct {
	// Name is the theme's name.
	Name string `json:"name"`
	// Members lists the theme's learning identities, sorted.
	Members []string `json:"members"`
}

// DeferSmallThemes splits themes into those that open or update a rolling
// PR and the new themes held back for having fewer than minSize members.
// Only new themes (no existing compiled article) are deferred: a theme
// that adds to an existing article is a small, reviewable update whatever
// its size. A minSize of 1 or less defers nothing. Order is preserved in
// both results.
func DeferSmallThemes(themes []Theme, minSize int) (kept []Theme, deferred []DeferredTheme) {
	kept = make([]Theme, 0, len(themes))
	for _, t := range themes {
		if t.ExistingArticle == "" && len(t.Members) < minSize {
			deferred = append(deferred, DeferredTheme{Name: t.Name, Members: t.Members})
			continue
		}
		kept = append(kept, t)
	}
	return kept, deferred
}

// deferredThemeNames returns the deferred themes' names, sorted, or nil
// when there are none (so the run record omits the field).
func deferredThemeNames(deferred []DeferredTheme) []string {
	if len(deferred) == 0 {
		return nil
	}
	names := make([]string, 0, len(deferred))
	for _, d := range deferred {
		names = append(names, d.Name)
	}
	sort.Strings(names)
	return names
}

// deferredMemberCount totals the learnings held back in deferred.
func deferredMemberCount(deferred []DeferredTheme) int {
	n := 0
	for _, d := range deferred {
		n += len(d.Members)
	}
	return n
}
