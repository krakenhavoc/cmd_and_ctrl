package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// bites.go is #6700's Config.PriceBites: a cast whose target entry
// declares a biter (`bites` on the wire, ADR 0126's amendment of
// 2026-12-18) is priced by what the biter's damage does.
//
// Bite Down's "target creature you control deals damage equal to its
// power to target creature or planeswalker you don't control" declared
// only `remove`, so the heuristic priced both picks as removal: the bot's
// own biter as a creature it loses (own_removal.go) and the recipient as
// removed whatever bit it. In #3615's round 9 (`judged-a8d07aa9-807-s2`)
// it cast Bite Down with Elvish Mystic at Aurelia, the Law Above, whose
// Spirit Mantle gives protection from creatures: the damage is prevented
// (CR 702.16e) and the card is wasted.
//
// With the switch, the biter's pick costs nothing (a one-sided bite does
// not hurt it) and every other pick is priced as declared damage equal
// to the biter's power from the biter (damageCardValue: removal if it
// kills, a chip if not), nothing at all when the recipient has
// protection from the biter. Off, both picks keep the removal price.
//
// #8308 (Config.PriceBiterCounters): a bite whose biter gets +1/+1
// counters first declares them (`biter_counters`), and the damage is the
// grown power. Archdruid's Charm's bullet ("put a +1/+1 counter on target
// creature you control. It deals damage equal to its power to target
// creature you don't control") declared only `remove`, so every recipient
// was priced as removed: bot136's seed 1361006, turn 8, cast it at a 4/4
// Beast with a biter of at most 3 power after the counter (+7.26), and the
// Beast lived. It now prices that pick as a chip, and a recipient the
// grown power kills as removal. Off (`heuristic-without:PriceBiterCounters`)
// the bite reads the biter's power as it stands.

// biterOf is the creature a move's declared biter pick names, nil when
// the switch is off or no pick declares one.
func (p *Policy) biterOf(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) *protocol.CardView {
	if !p.cfg.PriceBites {
		return nil
	}
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		if e := entryOf(t); e != nil && e.Bites {
			return st.bf[t.ID]
		}
	}
	return nil
}

// biterCounters is the +1/+1 counters the move's biter gets before it
// bites (#8308, Config.PriceBiterCounters): Archdruid's Charm's 1. Zero
// with the switch off, for a biter that can't have counters, and when no
// pick declares any.
func (p *Policy) biterCounters(biter *protocol.CardView, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) int {
	if !p.cfg.PriceBiterCounters || biter == nil || biter.CantHaveCounters {
		return 0
	}
	for _, t := range targets {
		if t.ID != biter.InstanceID {
			continue
		}
		if e := entryOf(t); e != nil && e.Bites {
			return max(e.BiterCounters, 0)
		}
	}
	return 0
}

// biteValue prices one pick of a bite: the biter itself at nothing, any
// other permanent as the biter's damage to it, at its power grown by the
// grow counters it gets first. False for a pick the view does not show on
// the battlefield, which keeps its old price.
func (p *Policy) biteValue(st *state, biter *protocol.CardView, grow int, t targetRef) (float64, bool) {
	if t.ID == biter.InstanceID {
		return 0, true
	}
	c := st.bf[t.ID]
	if c == nil {
		return 0, false
	}
	// CR 702.16e: damage from a source with the quality is prevented.
	if protectedFrom(c, biter) {
		return 0, true
	}
	return p.damageCardValue(st, t.ID, max(biter.Power+grow, 0), biter)
}
