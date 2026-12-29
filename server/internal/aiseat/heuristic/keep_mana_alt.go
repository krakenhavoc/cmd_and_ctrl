package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_alt.go is Config.KeepHeldAltCost (#10278): a held card whose
// printed cost the cast being paid cannot spare is reserved at an
// alternative mana cost the cast can.
//
// holdUp prices a hold at the cast it would make, and with
// HoldTakesCheapestCast that is the cheapest: Baleful Mastery's {1}{B}
// over its printed {3}{B}. The mana keep reserved only the printed
// cost, so beside Olivia, Opulent Outlaw's six mana, {3}{B} could not be
// kept, the card reserved nothing, and the sources locked for their own
// worth were a Plains and a Mountain. The auto-tapper then paid Olivia
// with every black source and the held answer was stranded (seed
// 15250802, seq 1515). Now each held card carries its alternative mana
// costs, cheapest first, and a reserve that cannot take the printed cost
// tries them in turn.
//
// Only an alternative that charges mana and casts the face the card
// shows counts: a manaless one already keeps nothing
// (hasManalessAlternative), and another face is another spell. One whose
// card-shaped half nothing can pay (PayOptions present and empty) or
// whose life the opponent cannot gain (OpponentGainsLife with no
// option) cannot be taken (CR 118.3), so it reserves nothing.

// heldAltCosts are c's alternative mana costs worth a reserve, cheapest
// first, each cheaper than `printed`. Nil with Config.KeepHeldAltCost off.
func (st *state) heldAltCosts(c *protocol.CardView, printed manaCost) []manaCost {
	if !st.keepHeldAlt {
		return nil
	}
	var out []manaCost
	for i := range c.AlternativeCosts {
		ac := &c.AlternativeCosts[i]
		if ac.ManaCost == "" || ac.CastsFace != 0 {
			continue
		}
		if ac.PayOptions != nil && len(ac.PayOptions.Cards) == 0 && len(ac.PayOptions.Players) == 0 {
			continue
		}
		if ac.OpponentGainsLife > 0 && len(ac.OpponentOptions) == 0 {
			continue
		}
		cost := parseManaCost(ac.ManaCost, 0)
		if cost.total() == 0 || cost.total() >= printed.total() {
			continue
		}
		out = append(out, cost)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].total() < out[j].total() })
	return out
}

// sparePickAlt is sparePick for held card h: its printed cost first,
// then each of its alternatives in turn.
func (k *manaKeep) sparePickAlt(h keepHeld, cast manaCost, castColours manaUnit, taken map[int]bool) ([]keepPick, bool) {
	if pick, ok := k.sparePick(h.id, h.cost, cast, castColours, taken); ok {
		return pick, true
	}
	for _, alt := range h.alts {
		if pick, ok := k.sparePick(h.id, alt, cast, castColours, taken); ok {
			return pick, true
		}
	}
	return nil, false
}
