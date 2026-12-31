package main

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/collate"
)

// Keep the two searchable forms together so queries don't have to scan the
// definitions and examples or sort full entries on each page request.
type searchTitle struct {
	short string // without parenthetical content
	full  string // includes parenthetical content
	entry int
}

var searchIndex []searchTitle

func buildSearchIndex(entries []Entry, collator *collate.Collator) []searchTitle {
	index := make([]searchTitle, len(entries))
	for i := range entries {
		index[i] = searchTitle{entries[i].TitleNormalizedWpc, entries[i].TitleNormalizedWp, i}
	}
	// Keep export order for homonyms with identical sort keys.
	slices.SortStableFunc(index, func(a, b searchTitle) int {
		if cmp := collator.CompareString(a.short, b.short); cmp != 0 {
			return cmp
		}
		return collator.CompareString(a.full, b.full)
	})
	return index
}

func searchMatcher(query, mode string) func(string) bool {
	switch mode {
	case SearchModeComencaPer:
		return func(s string) bool { return strings.HasPrefix(s, query) }
	case SearchModeAcabaEn:
		return func(s string) bool { return strings.HasSuffix(s, query) }
	case SearchModeCoincident:
		return func(s string) bool { return s == query }
	default:
		// Conté matches whole words. Reject non-candidates before checking
		// Unicode word boundaries on either side of the literal query.
		words, err := regexp.Compile(`(^|[^\p{L}\p{M}])` + regexp.QuoteMeta(query) + `([^\p{L}\p{M}]|$)`)
		if err != nil {
			return func(string) bool { return false }
		}
		return func(s string) bool { return strings.Contains(s, query) && words.MatchString(s) }
	}
}

// getEntries returns one page of results in Catalan order and the total match count.
func getEntries(normalizedQuery, searchMode string, page, pageSize int) ([]Entry, int) {
	if normalizedQuery == "" || page < 1 || pageSize < 1 {
		return nil, 0
	}
	match := searchMatcher(normalizedQuery, searchMode)
	var exact, other []int
	for _, title := range searchIndex {
		if !match(title.short) && (title.short == title.full || !match(title.full)) {
			continue
		}
		if (searchMode == SearchModeConte || searchMode == "") && (title.short == normalizedQuery || title.full == normalizedQuery) {
			exact = append(exact, title.entry)
		} else {
			other = append(other, title.entry)
		}
	}

	total := len(exact) + len(other)
	// Check the page before multiplying, even for arbitrarily large pagina values.
	if total == 0 || page-1 > (total-1)/pageSize {
		return nil, total
	}
	start := (page - 1) * pageSize
	entries := make([]Entry, min(pageSize, total-start))
	for i := range entries {
		pos := start + i
		if pos < len(exact) {
			entries[i] = AllEntries[exact[pos]]
		} else {
			entries[i] = AllEntries[other[pos-len(exact)]]
		}
	}
	return entries, total
}
