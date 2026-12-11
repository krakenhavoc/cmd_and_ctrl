package deck

import (
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// artist_printings.go — a card's printing by a named illustrator, for "cards
// you own with the same artist ... from outside the game" (Greatest Show in
// the Multiverse, S82 GAP12, #6479). A player whose pool is the card
// database (ADR 0198) owns every printing of a card, so naming a card "by
// Rebecca Guay" takes that card's Rebecca Guay printing, and the card minted
// into their container carries her credit.

var _ game.OutsideArtistPrintingSource = (*Collection)(nil)

// artistPrintingIndex maps a lower-cased illustrator to the printing, per
// oracle ID, that credits them: one index load's worth.
type artistPrintingIndex struct {
	builtAt time.Time
	by      map[string]map[uuid.UUID]cards.Card
}

var (
	artistPrintingMu    sync.Mutex
	artistPrintingCache = map[*Collection]*artistPrintingIndex{}
)

// artistPrintings returns the index, rebuilt when the card index has been
// reloaded since it was last built. Of two printings of one card by one
// artist it keeps an English one, then the one with the smaller printing
// ID, so the choice does not depend on map order.
func (col *Collection) artistPrintings() *artistPrintingIndex {
	if col == nil || col.idx == nil {
		return &artistPrintingIndex{}
	}
	artistPrintingMu.Lock()
	defer artistPrintingMu.Unlock()
	loaded := col.idx.LoadedAt()
	if l := artistPrintingCache[col]; l != nil && l.builtAt.Equal(loaded) {
		return l
	}
	l := &artistPrintingIndex{builtAt: loaded, by: map[string]map[uuid.UUID]cards.Card{}}
	better := func(a, b cards.Card) bool {
		aEn, bEn := a.Lang == "" || a.Lang == "en", b.Lang == "" || b.Lang == "en"
		if aEn != bEn {
			return aEn
		}
		return a.ID.String() < b.ID.String()
	}
	col.idx.EachPrinting(func(c cards.Card) {
		if c.OracleID == uuid.Nil || !collectible(c) {
			return
		}
		credits := splitArtists(c.Artist)
		for _, f := range c.CardFaces {
			credits = append(credits, splitArtists(f.Artist)...)
		}
		for _, a := range credits {
			k := strings.ToLower(a)
			m := l.by[k]
			if m == nil {
				m = map[uuid.UUID]cards.Card{}
				l.by[k] = m
			}
			if have, ok := m[c.OracleID]; !ok || better(c, have) {
				m[c.OracleID] = c
			}
		}
	})
	artistPrintingCache[col] = l
	return l
}

// PrintingByArtist is game.OutsideArtistPrintingSource's lookup: the
// collectible card named `name`, as its printing credited to `artist`
// (compared case-insensitively; a credit "A & B" credits each), built the
// way a deck import builds a card. False when the card has no such printing.
func (col *Collection) PrintingByArtist(name, artist string) (game.Card, bool) {
	if col == nil || col.idx == nil {
		return game.Card{}, false
	}
	base, ok := col.idx.FindByName(name)
	if !ok || !collectible(base) {
		return game.Card{}, false
	}
	c, ok := col.artistPrintings().by[strings.ToLower(strings.TrimSpace(artist))][base.OracleID]
	if !ok {
		return game.Card{}, false
	}
	return toGameCard(c, false), true
}
