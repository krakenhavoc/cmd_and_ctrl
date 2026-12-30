package heuristic

import (
	"maps"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// color_short.go is two #7615 terms of the discard price, both from
// judged-c340ace4-642-s3: on three lands, told to discard by Necrogoyf,
// the bot gave up its only land in hand over Vihaan, Goldwaker ({R}{W}{B}).
//
//   - Config.ShortPaysPipsOnce. manaShort counted a source once for each
//     colour it makes, so one Spectator Seating ({R} or {W}) paid both of
//     Vihaan's pips and he looked castable. A source now pays as many pips
//     as it makes mana, and the gap is the pips no assignment pays.
//   - Config.DiscardKeepsLastLand. A discard that pays a cost already
//     charges LastLandDiscard more for the last land in hand while the bot
//     has fewer than LandsWanted sources (discardCost): it is the next
//     land drop. A discard the bot is told to make now charges it too.

// colorSource is one mana source for the pips of a cost: the colours it
// can make and how many mana it makes at once.
type colorSource struct {
	colors map[string]bool
	mana   int
}

// colorSourceOf reads c's repeatable mana abilities as producedColors
// does. The mana is what one activation adds with its own cost not taken
// off: a Signet's {1} may come from a source of any colour, and the mana
// gap counts it.
func colorSourceOf(c *protocol.CardView) (colorSource, bool) {
	s := colorSource{colors: producedColors(c)}
	if len(s.colors) == 0 {
		return s, false
	}
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost && !ab.SacrificeCost && !ab.ExileSelf && !ab.AddsNoMana {
			s.mana = max(s.mana, manaAmount(ab.Produced))
		}
	}
	return s, true
}

// pipsUnpaid is how many of pips the sources can't pay together, each
// source paying at most its mana.
func pipsUnpaid(pips map[string]int, sources []colorSource) int {
	var want []string
	for _, k := range slices.Sorted(maps.Keys(pips)) {
		for range pips[k] {
			want = append(want, k)
		}
	}
	paidBy := make([][]int, len(sources)) // the pips each source pays
	var pay func(pip int, tried []bool) bool
	pay = func(pip int, tried []bool) bool {
		for s := range sources {
			if tried[s] || !sources[s].colors[want[pip]] {
				continue
			}
			tried[s] = true
			if len(paidBy[s]) < sources[s].mana {
				paidBy[s] = append(paidBy[s], pip)
				return true
			}
			for i, other := range paidBy[s] {
				if pay(other, tried) {
					paidBy[s][i] = pip
					return true
				}
			}
		}
		return false
	}
	short := 0
	for pip := range want {
		if !pay(pip, make([]bool, len(sources))) {
			short++
		}
	}
	return short
}

// colorGap is how many of c's coloured pips the bot's sources and the
// lands in its hand, leaving out `without` and c itself, can't pay.
func (st *state) colorGap(c *protocol.CardView, without string) int {
	pips := colorPips(c.ManaCost)
	if len(pips) == 0 {
		return 0
	}
	var sources []colorSource
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			if s, ok := colorSourceOf(b); ok {
				sources = append(sources, s)
			}
		}
	}
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if !isLand(h) || h.InstanceID == c.InstanceID || h.InstanceID == without {
			continue
		}
		if s, ok := colorSourceOf(h); ok {
			sources = append(sources, s)
		}
	}
	return pipsUnpaid(pips, sources)
}

// lastLandKeep is what c, the only land in the bot's hand, is worth on top
// while the bot has fewer than LandsWanted mana sources.
func (st *state) lastLandKeep(cfg Config, c *protocol.CardView, sources int) float64 {
	if !cfg.DiscardKeepsLastLand || sources >= cfg.LandsWanted {
		return 0
	}
	held := false
	hand := st.seatHand()
	for i := range hand {
		switch {
		case hand[i].InstanceID == c.InstanceID:
			held = true
		case isLand(&hand[i]):
			return 0
		}
	}
	if !held {
		return 0
	}
	return cfg.LastLandDiscard
}
