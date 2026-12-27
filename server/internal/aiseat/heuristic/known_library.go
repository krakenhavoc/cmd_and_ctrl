package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// known_library.go is Config.KnownLibraryCards (ADR 0247 amendment 4,
// #8625): the own-library model reads the library cards the bot knows
// where they lie.
//
// The model spread every card still in the library evenly over it. A land
// the bot had just scryed to the bottom still counted towards its next
// draw, and a land it had left on top was only as likely as any other.
//
// Nothing is remembered here. The seat's view of its own library shows
// the cards it knows, by name and in place, and the engine forgets them
// at a shuffle (protocol's redactOwnLibrary). Every other card there is
// nameless and its place says nothing, so only cards marked KnownByYou
// are read.
//
// While the bot is handling the library (a search, a scry, a look, a
// put-back) the cards on show are about to move, so none is read.

// knownCard is what the model asks of a library card the bot knows.
type knownCard struct {
	land, wipe bool
	mv         int
}

// libraryHandled is the prompt kinds that leave the chooser's library in
// another order, or shuffled.
var libraryHandled = map[string]bool{
	choiceScry: true, choiceSurveil: true, choiceLookAtTop: true,
	choicePutInLibrary: true, choiceRevealPick: true, choiceSearchLibrary: true,
}

// knownLibraryCards is the cards of the bot's library it knows, by depth
// (0 is the top), and how many of each name. Both are nil when it knows
// none, with the switch off, or while the bot handles its library.
func (p *Policy) knownLibraryCards(st *state) (map[int]knownCard, map[string]int) {
	if !p.cfg.KnownLibraryCards || st.view == nil {
		return nil, nil
	}
	cards := st.seat.Library.Cards
	if len(cards) > st.seat.Library.Count {
		return nil, nil
	}
	for i := range st.view.PendingChoices {
		if ch := &st.view.PendingChoices[i]; ch.Chooser == st.me && libraryHandled[ch.Kind] {
			return nil, nil
		}
	}
	var known map[int]knownCard
	var names map[string]int
	for i := range cards {
		c := &cards[i]
		if !c.KnownByYou || c.Name == "" || c.Owner != st.me {
			continue
		}
		if known == nil {
			known, names = map[int]knownCard{}, map[string]int{}
		}
		// The last card of a library is its top.
		known[len(cards)-1-i] = p.knownCardOf(c)
		names[c.Name]++
	}
	return known, names
}

func (p *Policy) knownCardOf(c *protocol.CardView) knownCard {
	return knownCard{
		land: isLand(c),
		wipe: p.ownNames != nil && p.ownNames.wipes[c.Name],
		mv:   min(max(manaValue(c.ManaCost, 0), 0), ownLibraryMaxMV),
	}
}

// withKnown is the model of a library made of the known cards and of
// pool, the cards at the places the bot does not know.
func (pool *ownLibrary) withKnown(known map[int]knownCard) *ownLibrary {
	m := *pool
	m.known, m.pool = known, pool
	m.lib += len(known)
	for _, k := range known {
		if k.wipe {
			m.wipes++
		}
		if k.land {
			m.lands++
		} else {
			m.spellsAt[k.mv]++
		}
	}
	return &m
}

// next is the known cards among the library's top n that are hits, and
// the number of the top n the bot does not know.
func (m *ownLibrary) next(n int, hit func(knownCard) bool) (hits, unknown int) {
	for d := range min(n, m.lib) {
		k, ok := m.known[d]
		switch {
		case !ok:
			unknown++
		case hit(k):
			hits++
		}
	}
	return hits, unknown
}

// nextHolds is the chance that the top n cards hold a hit, poolHits of
// them expected among the cards the bot does not know.
func (m *ownLibrary) nextHolds(n int, hit func(knownCard) bool, poolHits float64) float64 {
	hits, unknown := m.next(n, hit)
	if hits > 0 {
		return 1
	}
	return hypergeomAny(m.pool.lib, min(int(math.Round(poolHits)), m.pool.lib), unknown)
}

func (m *ownLibrary) nextHoldsLand(n int) float64 {
	return m.nextHolds(n, func(k knownCard) bool { return k.land }, m.pool.lands)
}

func (m *ownLibrary) nextHoldsWipe(n int) float64 {
	return m.nextHolds(n, func(k knownCard) bool { return k.wipe }, m.pool.wipes)
}

// nextHoldsSpell is nextHolds for a nonland card of mana value maxMV or
// less, or of any when maxMV < 0.
func (m *ownLibrary) nextHoldsSpell(n, maxMV int) float64 {
	return m.nextHolds(n, func(k knownCard) bool { return !k.land && (maxMV < 0 || k.mv <= maxMV) },
		m.pool.spellShare(maxMV)*float64(m.pool.lib))
}

// landsInNext is the lands expected among the top n cards.
func (m *ownLibrary) landsInNext(n int) float64 {
	hits, unknown := m.next(n, func(k knownCard) bool { return k.land })
	return float64(hits) + float64(unknown)*m.pool.landShare()
}

// expectedLandsInNext is the lands expected among the bot's next n cards:
// read off the known cards when there are any, and n times the library's
// land share otherwise.
func (st *state) expectedLandsInNext(n int) float64 {
	if st.ownLib != nil && st.ownLib.known != nil {
		return st.ownLib.landsInNext(n)
	}
	return st.libraryLandShare() * float64(n)
}
