package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_land_mana.go: a land search reads the rest of what a land's mana
// does for the bot (#7343, Config.SearchReadsLandMana). It adds to
// search_short_color.go, which reads only the coloured pips a card insists
// on:
//
//   - A commander's hybrid pips name the deck's colours. Kaust, Eyes of
//     the Glade costs {R/W}{G}, so white asked for nothing and Cultivate
//     took a fifth green source over the third white one
//     (judged-544f4de2-1304-s0).
//   - {C} in a cost is a need like a colour's (CR 107.4c: only colourless
//     mana pays it), and a land's second mana is worth a mana source while
//     a card the bot holds can spend it. With Inversion Behemoth's
//     {2}{C}{C} in hand and nine lands, Sylvan Scrying took a Forest over
//     Shrine of the Forsaken Gods (judged-28468979-2258-s2).
//   - A land searched to the hand after the turn's land drop is played
//     next turn, so its entry is read off the board as for a land put
//     onto the battlefield, and one the view can't say enters untapped
//     (Foreboding Ruins, with no Swamp or Mountain to reveal) loses a tie
//     to one that does (judged-b07b72d9-545-s2).

// searchHybridNeed adds one to need for each colour in a hybrid pip of the
// bot's commanders, in the command zone or on the battlefield.
func (st *state) searchHybridNeed(need map[string]int) {
	add := func(cost string) {
		for _, sym := range manaSymbols(cost) {
			if !strings.Contains(sym, "/") {
				continue
			}
			for _, part := range strings.Split(sym, "/") {
				switch part {
				case "W", "U", "B", "R", "G":
					need[part]++
				}
			}
		}
	}
	if st.seat != nil {
		for i := range st.seat.Command.Cards {
			add(st.seat.Command.Cards[i].ManaCost)
		}
	}
	for _, b := range st.bf {
		if b.Controller == st.me && b.IsCommander {
			add(b.ManaCost)
		}
	}
}

// searchedColorlessFill is what land c is worth for the {C} pips of the
// cards the bot needs: the fit a colour's source earns, plus
// searchShortColorBonus while one card has more {C} than the bot has
// repeatable sources of it.
func (st *state) searchedColorlessFill(cfg Config, c *protocol.CardView) float64 {
	if !cfg.SearchReadsLandMana || !makesColorless(c) {
		return 0
	}
	most := 0
	for _, h := range st.searchNeedCards() {
		n := 0
		for _, sym := range manaSymbols(h.ManaCost) {
			if sym == "C" {
				n++
			}
		}
		most = max(most, n)
	}
	if most == 0 {
		return 0
	}
	have := 0
	for _, b := range st.bf {
		if b.Controller == st.me && makesColorless(b) {
			have++
		}
	}
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && hand[i].InstanceID != c.InstanceID && makesColorless(&hand[i]) {
			have++
		}
	}
	v := cfg.LandColorNeed / float64(1+have)
	if have < most {
		v += searchShortColorBonus
	}
	return v
}

// makesColorless reports whether c has a repeatable mana row that adds {C}.
func makesColorless(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost && !ab.SacrificeCost && !ab.ExileSelf && !ab.AddsNoMana && !ab.ConditionUnmet && strings.Contains(ab.Produced, "C") {
			return true
		}
	}
	return false
}

// searchNeedCards is the cards searchColorPipsMax reads: the nonland cards
// in hand, the command zone, and the bot's commanders on the battlefield.
func (st *state) searchNeedCards() []*protocol.CardView {
	var out []*protocol.CardView
	hand := st.seatHand()
	for i := range hand {
		if !isLand(&hand[i]) {
			out = append(out, &hand[i])
		}
	}
	if st.seat != nil {
		for i := range st.seat.Command.Cards {
			out = append(out, &st.seat.Command.Cards[i])
		}
	}
	for _, b := range st.bf {
		if b.Controller == st.me && b.IsCommander {
			out = append(out, b)
		}
	}
	return out
}

// searchRestrictedShare is what a land's extra mana is worth, as a share of
// an unrestricted one's, when it may be spent only on some casts.
const searchRestrictedShare = 0.5

// searchExtraMana is a mana source for each mana past the first that one
// tap of land c makes and a nonland card in hand could spend. A row whose
// condition is unmet makes nothing, and a restricted one counts only for a
// cast it admits, at searchRestrictedShare: Shrine of the Forsaken Gods'
// {C}{C} loses to the Urza's Mine that completes Tron
// (judged-69625d51-1751-s3). searchComputedMana prices a computed row, and
// bounceLandDrop a land that returns another for its second mana.
func (p *Policy) searchExtraMana(st *state, c *protocol.CardView) float64 {
	if !p.cfg.SearchReadsLandMana || c == nil || !isLand(c) || p.searchComputedMana(st, c) > 0 ||
		c.Purpose != nil && c.Purpose.ReturnsLandOnEntry {
		return 0
	}
	src, ok := manaSourceOf(c, p.manaModel(st))
	if !ok || src.input > 0 || len(src.units) < 2 {
		return 0
	}
	best := 0.0
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if isLand(h) || h.ManaCost == "" {
			continue
		}
		cost := parseManaCost(h.ManaCost, 0)
		cost.admits = st.castAdmits(h, "hand", h.ActiveFace, 0)
		var v float64
		for i, u := range src.units[:min(len(src.units), max(manaValue(h.ManaCost, 0), 1))] {
			switch {
			case i == 0 || u.payable(cost)&manaAny == 0:
			case u.class() != 0:
				v += searchRestrictedShare
			default:
				v++
			}
		}
		best = max(best, v)
	}
	return st.w.ManaSource * best
}

// searchedHandEntry is what the entry of a land searched to the hand after
// the land drop costs, with the switch on: the tapped gap for one that
// would enter tapped off the board as it is, and searchEntryTie for one
// that asks life or whose entry the view does not state.
func (p *Policy) searchedHandEntry(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.SearchReadsLandMana {
		return 0, false
	}
	if p.searchedLandEntry(st, c) == "tapped" {
		return -(st.w.ManaSource - st.w.TappedManaSource), true
	}
	if p.landEntersUntapped(st, c) {
		return 0, true
	}
	return -searchEntryTie, true
}
