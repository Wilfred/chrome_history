package history

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Keep the database's recency and URL order when scores tie.
func rankEntries(entries []*EntryDao, terms []string) {
	type rankedEntry struct {
		entry  *EntryDao
		prefix bool
		score  float64
	}
	ranked := make([]rankedEntry, len(entries))
	for i, entry := range entries {
		quality := matchQuality(entry.Title, entry.URL, terms)
		// Each quality point doubles the visit count's weight. Each 30 days
		// of age halves it. Comparing log2 scores cancels the current date.
		visitDay := float64(entry.LastVisitTime) / (24 * 60 * 60 * 1e6)
		score := visitDay + 30*(math.Log2(float64(max(entry.VisitCount, 1)))+float64(quality))
		ranked[i] = rankedEntry{entry, quality > 0, score}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		// A word prefix always beats an incidental substring.
		if ranked[i].prefix != ranked[j].prefix {
			return ranked[i].prefix
		}
		return ranked[i].score > ranked[j].score
	})
	for i, result := range ranked {
		entries[i] = result.entry
	}
}

// Match a title phrase, ordered title prefixes,
// prefixes anywhere, or incidental substrings, in decreasing order.
func matchQuality(title, url string, terms []string) int {
	if wordPrefixEnd(title, strings.Join(terms, " "), 0) >= 0 {
		return 3
	}
	if orderedPrefixes(title, terms) {
		return 2
	}
	for _, term := range terms {
		if wordPrefixEnd(title, term, 0) < 0 && wordPrefixEnd(url, term, 0) < 0 {
			return 0
		}
	}
	return 1
}

func orderedPrefixes(title string, terms []string) bool {
	offset := 0
	for _, term := range terms {
		offset = wordPrefixEnd(title, term, offset)
		if offset < 0 {
			return false
		}
	}
	return true
}

// Return the end of the match in lowercase byte offsets, or -1. Check
// boundaries in the original text to recognize CamelCase and HTTPServer.
func wordPrefixEnd(text, term string, offset int) int {
	folded := strings.ToLower(text)
	term = strings.ToLower(term)
	pos := 0
	var prev rune
	for i, r := range text {
		boundary := i == 0 || (!unicode.IsLetter(prev) && !unicode.IsNumber(prev))
		if unicode.IsUpper(r) {
			next, _ := utf8.DecodeRuneInString(text[i+utf8.RuneLen(r):])
			boundary = boundary || unicode.IsLower(prev) || unicode.IsNumber(prev) ||
				(unicode.IsUpper(prev) && unicode.IsLower(next))
		}
		if pos >= offset && boundary && strings.HasPrefix(folded[pos:], term) {
			return pos + len(term)
		}
		pos += utf8.RuneLen(unicode.ToLower(r))
		prev = r
	}
	return -1
}
