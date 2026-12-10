package deck

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// artists.go — the card database seen as the S8-35 vocabularies (#6479,
// owner answer Q17 (a)): every illustrator Scryfall credits, for "choose
// an artist", and a card's Oracle rules text, for "with the chosen word in
// its rules text".

var _ game.ArtistSource = (*Collection)(nil)

// artistList is the sorted, de-duplicated artist vocabulary of one index
// load, and the lower-cased form of each name for matching.
type artistList struct {
	builtAt time.Time
	names   []string
	lower   map[string]string
}

var (
	artistMu    sync.Mutex
	artistCache = map[*Collection]*artistList{}
)

// splitArtists splits a Scryfall artist line into the illustrators it
// credits ("A & B" credits both).
func splitArtists(line string) []string {
	var out []string
	for _, a := range strings.Split(line, "&") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// artists returns the vocabulary, rebuilt when the index has been
// reloaded since it was last built.
func (col *Collection) artists() *artistList {
	if col == nil || col.idx == nil {
		return &artistList{}
	}
	artistMu.Lock()
	defer artistMu.Unlock()
	loaded := col.idx.LoadedAt()
	if l := artistCache[col]; l != nil && l.builtAt.Equal(loaded) {
		return l
	}
	l := &artistList{builtAt: loaded, lower: map[string]string{}}
	add := func(line string) {
		for _, a := range splitArtists(line) {
			k := strings.ToLower(a)
			if _, ok := l.lower[k]; !ok {
				l.lower[k] = a
				l.names = append(l.names, a)
			}
		}
	}
	col.idx.EachPrinting(func(c cards.Card) {
		add(c.Artist)
		for _, f := range c.CardFaces {
			add(f.Artist)
		}
	})
	sort.Strings(l.names)
	artistCache[col] = l
	return l
}

// CanonicalArtist is game.ArtistSource's check: the vocabulary's spelling
// of name, compared case-insensitively on trimmed text.
func (col *Collection) CanonicalArtist(name string) (string, bool) {
	a, ok := col.artists().lower[strings.ToLower(strings.TrimSpace(name))]
	return a, ok
}

// SearchArtists is game.ArtistSource's search: up to limit artists whose
// name contains q, exact match first, then prefix matches (of the name or
// of any of its words), then the rest, each group alphabetical.
func (col *Collection) SearchArtists(q string, limit int) []string {
	want := strings.ToLower(strings.TrimSpace(q))
	if want == "" || limit <= 0 {
		return nil
	}
	l := col.artists()
	var exact, prefix, contains []string
	for _, a := range l.names {
		low := strings.ToLower(a)
		switch {
		case low == want:
			exact = append(exact, a)
		case strings.HasPrefix(low, want) || strings.Contains(low, " "+want):
			prefix = append(prefix, a)
		case strings.Contains(low, want):
			contains = append(contains, a)
		}
	}
	out := append(append(exact, prefix...), contains...)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// OracleRulesText is game.OracleRulesText: the Oracle text of the card
// with this oracle ID, each face's joined by a blank line.
func (col *Collection) OracleRulesText(oracleID string) (string, bool) {
	if col == nil || col.idx == nil {
		return "", false
	}
	id, err := uuid.Parse(oracleID)
	if err != nil {
		return "", false
	}
	c, ok := col.idx.FindByOracleID(id)
	if !ok {
		return "", false
	}
	if c.OracleText != "" || len(c.CardFaces) == 0 {
		return c.OracleText, true
	}
	texts := make([]string, 0, len(c.CardFaces))
	for _, f := range c.CardFaces {
		texts = append(texts, f.OracleText)
	}
	return strings.Join(texts, "\n\n"), true
}
