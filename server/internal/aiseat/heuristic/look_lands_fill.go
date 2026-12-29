package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_lands_fill.go is Config.LookLandsFillOnce (#9814, data142).
//
// Seed 14210600, round 8: Master of Death's surveil 2, with Enhanced
// Surveillance's +2, showed Swamp, Swamp, River of Tears and Labyrinth of
// Skophos. The bot had five sources, no land in hand, and Charnel
// Serenade ({4}{B}{B}) one mana and one {B} short. It kept all four on
// top, so its next four draws were lands, when one Swamp covers both.
//
// drawFit (draw_fit.go, #7331) prices a shown land as a wanted draw
// while a hand card is within drawReach, and it prices each land alone:
// a surveil's answer never counted the lands it keeps on top. Every land
// cost the same to send away, so keeping all was never worse than
// keeping one, and with one keep score for every card legal offered no
// "keep the k best" answer (rankedScryAnswers, #9141) at all.
//
// With the switch on:
//
//   - an answer that keeps lands on top counts them: once the kept lands
//     reach LandsWanted and leave no hand card within drawReach short of
//     mana or of a colour (lookFillsHand), each land it sends away is
//     priced as a late land (ManaSource × 0.3), not a wanted one; and
//   - the ranking hook (scryKeepScores) prices the shown lands the hand
//     needs (lookFillLands: those making a missing colour first) as
//     wanted draws and the rest as late ones, so a mix of lands is ranked
//     and "keep the land the hand needs, the rest away" is offered.

// lookLateLand is a late land's draw value in ManaSource, as drawFit and
// landWantedValue price one.
const lookLateLand = 0.3

// lookFillsHand reports whether lands, drawn from a scry's or a surveil's
// kept cards, leave the bot wanting no further land: its sources, the
// lands in its hand and these reach LandsWanted, and every hand card
// within drawReach (as handWithinReach reads one) can be cast with them,
// its mana value and each colour's pips alike.
func (st *state) lookFillsHand(cfg Config, lands []*protocol.CardView) bool {
	if len(lands) == 0 {
		return false
	}
	sources := st.manaSources()
	held := st.landsHeldBut(&protocol.CardView{})
	if held+sources+len(lands) < st.landsWanted(cfg) {
		return false
	}
	have := st.colorSources()
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			for k := range producedColors(&hand[i]) {
				have[k]++
			}
		}
	}
	for _, l := range lands {
		for k := range producedColors(l) {
			have[k]++
		}
	}
	for i := range hand {
		c := &hand[i]
		if isLand(c) {
			continue
		}
		if cost := castCost(c); cost != c.ManaCost {
			half := *c
			half.ManaCost = cost
			c = &half
		}
		mv := manaValue(c.ManaCost, 0)
		if st.manaShort(Config{}, c, sources, "") == 0 || mv-sources-held > drawReach {
			continue
		}
		if mv > sources+held+len(lands) {
			return false
		}
		for k, n := range colorPips(c.ManaCost) {
			if n > have[k] {
				return false
			}
		}
	}
	return true
}

// lookFillLands is the fewest of lands, the bot's own lands a scry or a
// surveil shows, that fill its hand (lookFillsHand): those making a
// colour a within-reach hand card is short of first, then in the order
// shown. Nil when all of them together do not.
func (st *state) lookFillLands(cfg Config, lands []*protocol.CardView) map[string]bool {
	short := st.lookShortColors()
	order := append([]*protocol.CardView(nil), lands...)
	fixes := func(c *protocol.CardView) int {
		n := 0
		for k := range producedColors(c) {
			if short[k] {
				n++
			}
		}
		return n
	}
	sort.SliceStable(order, func(i, j int) bool { return fixes(order[i]) > fixes(order[j]) })
	for n := 1; n <= len(order); n++ {
		if st.lookFillsHand(cfg, order[:n]) {
			out := make(map[string]bool, n)
			for _, c := range order[:n] {
				out[c.InstanceID] = true
			}
			return out
		}
	}
	return nil
}

// lookShortColors is the colours some hand card within drawReach has
// more pips of than the bot's sources and the lands in its hand make.
func (st *state) lookShortColors() map[string]bool {
	out := map[string]bool{}
	sources := st.manaSources()
	held := st.landsHeldBut(&protocol.CardView{})
	have := st.colorSources()
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			for k := range producedColors(&hand[i]) {
				have[k]++
			}
		}
	}
	for i := range hand {
		c := &hand[i]
		if isLand(c) || manaValue(castCost(c), 0)-sources-held > drawReach {
			continue
		}
		for k, n := range colorPips(castCost(c)) {
			if n > have[k] {
				out[k] = true
			}
		}
	}
	return out
}

// lookKeptLands is the bot's own lands among a scry's or a surveil's
// shown cards that an answer sending away the cards in away keeps.
func (st *state) lookKeptLands(ch *protocol.PendingChoiceView, away []string) []*protocol.CardView {
	if ch == nil {
		return nil
	}
	gone := make(map[string]bool, len(away))
	for _, id := range away {
		gone[id] = true
	}
	var out []*protocol.CardView
	for i := range ch.Options {
		c := &ch.Options[i]
		if gone[c.InstanceID] || !isLand(c) || (c.Owner != "" && c.Owner != st.me) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// lookSurplus reports whether an answer to ch that sends away the cards
// in away keeps enough lands on top to fill the bot's hand, so a land it
// sends away is a late land. False with the switch off.
func (p *Policy) lookSurplus(st *state, ch *protocol.PendingChoiceView, away []string) bool {
	if !p.cfg.LookLandsFillOnce || len(away) == 0 {
		return false
	}
	return st.lookFillsHand(p.cfg, st.lookKeptLands(ch, away))
}

// lookAwayValue is the price of sending c, one card a scry or a surveil
// shows, away: ScryKeep less its draw value, and a land past the ones the
// answer keeps for the hand (surplus) at no more than a late land's.
func (st *state) lookAwayValue(cfg Config, c *protocol.CardView, surplus bool) float64 {
	d := st.drawValue(cfg, c)
	if surplus && c != nil && isLand(c) {
		d = min(d, st.w.ManaSource*lookLateLand)
	}
	return cfg.ScryKeep - d
}

// lookRankLands moves the keep score of each land ch shows past the ones
// the hand needs (lookFillLands) to a late land's, and gives the ones it
// needs a wanted draw's (ScryKeep less their draw value), so the lands of
// a look are ranked. Nothing with the switch off, fewer than two of the
// bot's own lands shown, or when the lands shown do not fill the hand.
func (p *Policy) lookRankLands(st *state, ch *protocol.PendingChoiceView, out map[string]float64) {
	if !p.cfg.LookLandsFillOnce || ch == nil {
		return
	}
	lands := st.lookKeptLands(ch, nil)
	if len(lands) < 2 {
		return
	}
	fill := st.lookFillLands(p.cfg, lands)
	if fill == nil {
		return
	}
	for _, c := range lands {
		out[c.InstanceID] = -st.lookAwayValue(p.cfg, c, !fill[c.InstanceID])
	}
}
