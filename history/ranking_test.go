package history

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMatchQuality(t *testing.T) {
	terms := []string{"rust", "analyzer"}
	assert.Equal(t, 3, matchQuality("Rust Analyzer News", "", terms))
	assert.Equal(t, 2, matchQuality("RustCodeAnalyzer", "", terms))
	assert.Equal(t, 1, matchQuality("Analyzer", "https://example.org/rust", terms))
	assert.Equal(t, 1, matchQuality("Analyzer for Rust", "", terms))
	assert.Equal(t, 0, matchQuality("Trust Analyzer", "", terms))
	assert.Equal(t, 2, matchQuality("KelvinHTTPServer", "", []string{"kelvin", "server"}))
	assert.Equal(t, 0, matchQuality("HTTPServer", "", []string{"ttp"}))
}

func TestRankEntries(t *testing.T) {
	const day = 24 * 60 * 60 * 1e6
	const now = 13217472000000000
	news := &EntryDao{Title: "Rust News", VisitCount: 1, LastVisitTime: now}
	frequent := &EntryDao{Title: "Rust Docs", VisitCount: 8, LastVisitTime: now - 5*day}
	tied := &EntryDao{Title: "Rust Blog", VisitCount: 2, LastVisitTime: now - 30*day}
	old := &EntryDao{Title: "Rust Archive", VisitCount: 100, LastVisitTime: now - 365*day}
	substring := &EntryDao{Title: "Trust", VisitCount: 1000000, LastVisitTime: now}

	// Two visits a month ago tie one today. Preserve recency for that tie.
	entries := []*EntryDao{substring, news, frequent, tied, old}
	rankEntries(entries, []string{"rust"})
	assert.Equal(t, []*EntryDao{frequent, news, tied, old, substring}, entries)
}

func TestTitlePhraseBonus(t *testing.T) {
	reversed := &EntryDao{Title: "Analyzer for Rust", VisitCount: 2}
	phrase := &EntryDao{Title: "Rust Analyzer", VisitCount: 1}
	entries := []*EntryDao{reversed, phrase}
	rankEntries(entries, []string{"rust", "analyzer"})
	assert.Same(t, phrase, entries[0])
}
