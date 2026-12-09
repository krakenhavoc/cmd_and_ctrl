package deck

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// type_lines.go — the card database seen as the S11-15 type-line
// vocabulary (#6479, owner answer Q32 (a)): every type line Scryfall
// prints, each face's on its own and a split card's whole line too, for
// The Fact Checker's "they tell you its ... type line".

var _ game.TypeLineSource = (*Collection)(nil)

// typeLineList is the sorted, de-duplicated vocabulary of one index load,
// keyed by its normalised form for matching.
type typeLineList struct {
	builtAt time.Time
	lines   []string
	byKey   map[string]string
}

var (
	typeLineMu    sync.Mutex
	typeLineCache = map[*Collection]*typeLineList{}
)

// typeLineKey folds case, dash style and spacing.
func typeLineKey(s string) string {
	s = strings.ReplaceAll(s, "—", "-")
	s = strings.ReplaceAll(s, "–", "-")
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// typeLines returns the vocabulary, rebuilt when the index has been
// reloaded since it was last built.
func (col *Collection) typeLines() *typeLineList {
	if col == nil || col.idx == nil {
		return &typeLineList{}
	}
	typeLineMu.Lock()
	defer typeLineMu.Unlock()
	loaded := col.idx.LoadedAt()
	if l := typeLineCache[col]; l != nil && l.builtAt.Equal(loaded) {
		return l
	}
	l := &typeLineList{builtAt: loaded, byKey: map[string]string{}}
	add := func(line string) {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			return
		}
		k := typeLineKey(line)
		if _, ok := l.byKey[k]; !ok {
			l.byKey[k] = line
			l.lines = append(l.lines, line)
		}
	}
	col.idx.EachPrinting(func(c cards.Card) {
		add(c.TypeLine)
		for _, f := range c.CardFaces {
			add(f.TypeLine)
		}
	})
	sort.Strings(l.lines)
	typeLineCache[col] = l
	return l
}

// CanonicalTypeLine is game.TypeLineSource's check: the vocabulary's
// spelling of line.
func (col *Collection) CanonicalTypeLine(line string) (string, bool) {
	t, ok := col.typeLines().byKey[typeLineKey(line)]
	return t, ok
}

// SearchTypeLines is game.TypeLineSource's search: up to limit type lines
// containing q, exact match first, then prefix matches (of the line or of
// any of its words), then the rest, shortest first within each group.
func (col *Collection) SearchTypeLines(q string, limit int) []string {
	want := typeLineKey(q)
	if want == "" || limit <= 0 {
		return nil
	}
	var exact, prefix, contains []string
	for _, t := range col.typeLines().lines {
		k := typeLineKey(t)
		switch {
		case k == want:
			exact = append(exact, t)
		case strings.HasPrefix(k, want) || strings.Contains(k, " "+want):
			prefix = append(prefix, t)
		case strings.Contains(k, want):
			contains = append(contains, t)
		}
	}
	byLength := func(s []string) {
		sort.SliceStable(s, func(i, j int) bool { return len(s[i]) < len(s[j]) })
	}
	byLength(prefix)
	byLength(contains)
	out := append(append(exact, prefix...), contains...)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
