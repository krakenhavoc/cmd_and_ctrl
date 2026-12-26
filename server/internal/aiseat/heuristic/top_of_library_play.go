package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// top_of_library_play.go is Config.PriceTopOfLibraryPlay (#8393): a
// permanent that lets the bot play or cast cards from the top of its
// library is worth the cards it will play from there.
//
// Mystic Forge was offered 24 times in data102 and never cast: in an
// all-colourless Eldrazi deck it was priced +2.20, a 4-mana artifact that
// does nothing, behind every creature and land drop. Its permission is now
// on its purpose (`top_of_library_play`, projected from the card's own
// filter), and its cast adds, for each of the bot's next engineTurns
// turns, the chance that the top card is one it may play, at a card in
// hand apiece: Phyrexian Arena's upkeep draw over the same window is two
// cards.
//
// The chance is a share of the library the bot can estimate, not one it
// is told. A land's is libraryLandEstimate's. A spell's is the share of
// the bot's own nonland cards it can see (hand, graveyard, exile, its
// permanents) that the filter admits, pulled toward topPlayPrior by
// topPlayPriorWeight cards while it has seen few. A filter with a clause
// the view does not say (`narrow`) counts half of the whole.
//
// A second such permanent adds nothing to what the first already opens.

// topPlayPrior is the share of nonland cards a typed filter is taken to
// admit before the bot has seen any, and topPlayPriorWeight how many seen
// cards that guess is worth.
const (
	topPlayPrior       = 0.25
	topPlayPriorWeight = 4
	topPlayNarrowShare = 0.5
)

// topOfLibraryPlayYield is what casting c adds through its top-of-library
// permission: zero for any other card, or with the switch off.
func (st *state) topOfLibraryPlayYield(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceTopOfLibraryPlay || c == nil || c.Purpose == nil || c.Purpose.TopOfLibraryPlay == nil {
		return 0
	}
	tp := *c.Purpose.TopOfLibraryPlay
	if st.view != nil {
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.Controller != st.me || b.Purpose == nil || b.Purpose.TopOfLibraryPlay == nil {
				continue
			}
			have := b.Purpose.TopOfLibraryPlay
			tp.Lands = tp.Lands && !have.Lands
			wide := have.Types == "" && have.CreatureTypes == "" && !have.Narrow
			same := have.Types == tp.Types && have.CreatureTypes == tp.CreatureTypes && have.Narrow == tp.Narrow
			if have.Spells && (wide || same) {
				tp.Spells = false
			}
		}
	}
	return st.topPlayShare(tp, c.InstanceID) * engineTurns * st.w.Hand
}

// topPlayShare is the chance that the top card of the bot's library is
// one tp lets it play, skipping the card being priced from the sample.
func (st *state) topPlayShare(tp protocol.TopOfLibraryPlayView, self string) float64 {
	lib, lands := st.libraryLandEstimate()
	if lib <= 0 {
		return 0
	}
	landShare := float64(lands) / float64(lib)
	share := 0.0
	if tp.Lands {
		share += landShare
	}
	if tp.Spells {
		frac := 1.0
		if tp.Types != "" || tp.CreatureTypes != "" {
			seen, match := st.ownNonlandSample(self, func(c *protocol.CardView) bool { return topPlayAdmits(tp, c) })
			frac = (float64(match) + topPlayPrior*topPlayPriorWeight) / float64(seen+topPlayPriorWeight)
		}
		share += (1 - landShare) * frac
	}
	if tp.Narrow {
		share *= topPlayNarrowShare
	}
	return min(share, 1)
}

// ownNonlandSample counts the bot's own nonland, nontoken cards it can
// see, and how many of them ok admits.
func (st *state) ownNonlandSample(self string, ok func(*protocol.CardView) bool) (seen, match int) {
	count := func(cards []protocol.CardView, mine bool) {
		for i := range cards {
			c := &cards[i]
			if c.IsToken || c.InstanceID == self || isLand(c) || mine && c.Owner != st.me {
				continue
			}
			seen++
			if ok(c) {
				match++
			}
		}
	}
	if st.seat != nil {
		count(st.seat.Hand.Cards, false)
		count(st.seat.Graveyard.Cards, false)
	}
	if st.view != nil {
		count(st.view.Battlefield.Cards, true)
		count(st.view.Exile.Cards, true)
	}
	return seen, match
}

// topPlayAdmits reports whether a nonland card c is a spell tp lets its
// controller cast from the top of their library.
func topPlayAdmits(tp protocol.TopOfLibraryPlayView, c *protocol.CardView) bool {
	if tp.Types != "" {
		ok := false
		for _, w := range strings.Fields(tp.Types) {
			switch w {
			case "colorless":
				ok = len(c.Colors) == 0
			case "noncreature":
				ok = !isCreature(c)
			default:
				ok = isType(c, w)
			}
			if ok {
				break
			}
		}
		if !ok {
			return false
		}
	}
	if tp.CreatureTypes != "" {
		for _, w := range strings.Fields(tp.CreatureTypes) {
			if hasSubtypeWord(c, strings.ToLower(w)) {
				return true
			}
		}
		return false
	}
	return true
}
