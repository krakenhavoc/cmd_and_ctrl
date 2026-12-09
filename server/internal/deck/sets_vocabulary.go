package deck

import (
	"sort"
	"strings"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sets_vocabulary.go — the card database seen as the S11-04 set
// vocabulary (#6479): every Magic set a printing in the index comes from,
// for "the symbol of your choice" (Greater Morphling). A set is answered
// and stored by its label, game.SetChoiceLabel ("War of the Spark (WAR)").

var _ game.SetSource = (*Collection)(nil)

// setEntry is one set of the vocabulary.
type setEntry struct {
	code, name, label string
}

// setList is the sorted vocabulary of one index load, and each set keyed
// by its lower-cased code, name and label for matching.
type setList struct {
	builtAt time.Time
	sets    []setEntry
	lower   map[string]setEntry
}

var setCache = map[*Collection]*setList{}

// setVocabulary returns the vocabulary, rebuilt when the index has been
// reloaded since it was last built. It shares artistMu with the artist
// vocabulary: both are built rarely and read under the same pattern.
func (col *Collection) setVocabulary() *setList {
	if col == nil || col.idx == nil {
		return &setList{}
	}
	artistMu.Lock()
	defer artistMu.Unlock()
	loaded := col.idx.LoadedAt()
	if l := setCache[col]; l != nil && l.builtAt.Equal(loaded) {
		return l
	}
	l := &setList{builtAt: loaded, lower: map[string]setEntry{}}
	byCode := map[string]setEntry{}
	col.idx.EachPrinting(func(c cards.Card) {
		code := strings.ToLower(strings.TrimSpace(c.SetCode))
		if code == "" {
			return
		}
		if e, ok := byCode[code]; ok && e.name != "" {
			return
		}
		name := strings.TrimSpace(c.SetName)
		byCode[code] = setEntry{code: code, name: name, label: game.SetChoiceLabel(code, name)}
	})
	for _, e := range byCode {
		l.sets = append(l.sets, e)
	}
	sort.Slice(l.sets, func(i, j int) bool { return l.sets[i].label < l.sets[j].label })
	// A code wins over a name or label another set happens to spell the
	// same way, so every set stays reachable by its code.
	for _, e := range l.sets {
		for _, k := range []string{e.label, e.name} {
			if k = strings.ToLower(k); k != "" {
				if _, taken := l.lower[k]; !taken {
					l.lower[k] = e
				}
			}
		}
	}
	for _, e := range l.sets {
		l.lower[e.code] = e
	}
	setCache[col] = l
	return l
}

// CanonicalSet is game.SetSource's check: the set q names by its code,
// name or label, compared case-insensitively on trimmed text.
func (col *Collection) CanonicalSet(q string) (code, name string, ok bool) {
	e, ok := col.setVocabulary().lower[strings.ToLower(strings.TrimSpace(q))]
	return e.code, e.name, ok
}

// SearchSets is game.SetSource's search: up to limit set labels whose
// name or code contains q, exact code or name first, then prefix matches
// (of the name, any of its words, or the code), then the rest, each group
// in label order.
func (col *Collection) SearchSets(q string, limit int) []string {
	want := strings.ToLower(strings.TrimSpace(q))
	if want == "" || limit <= 0 {
		return nil
	}
	var exact, prefix, contains []string
	for _, e := range col.setVocabulary().sets {
		name := strings.ToLower(e.name)
		switch {
		case e.code == want || name == want || strings.ToLower(e.label) == want:
			exact = append(exact, e.label)
		case strings.HasPrefix(name, want) || strings.Contains(name, " "+want) || strings.HasPrefix(e.code, want):
			prefix = append(prefix, e.label)
		case strings.Contains(name, want):
			contains = append(contains, e.label)
		}
	}
	out := append(append(exact, prefix...), contains...)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
