package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_combat.go — #7692: the crack-back counts the +1/+1 counters
// an opponent's own beginning-of-combat triggers put on its team before
// it swings (Config.CrackBackCombatCounters).
//
// Ouroboroid's "At the beginning of combat on your turn, put X +1/+1
// counters on each creature you control, where X is this creature's
// power" stood at 9 power beside Doubling Season in deal 1023ce24: its
// controller's 9, 9 and 3 power were 27, 27 and 21 as they next attacked,
// and the crack-back read 9, 9 and 3.
//
// A row counts when it declares Fires your_combat and either TeamCounters
// (Hakbal of the Surging Soul's Merfolk, Hollowhenge Huntmaster's two) or
// TeamCountersSourcePower (Ouroboroid). It costs nothing and fires once a
// turn. The rows with a printed number go first, so a source whose power
// is the number reads it with their counters on. Each placement passes
// through the counter doublers and the extra counters its controller's
// permanents declare (DoublesPlusOneCounters, ExtraPlusOneCounters).
//
// This growth is apart from the activated growth of
// Config.CrackBackTeamGrowth (crack_back_growth.go), which reads only
// activated rows, so no row counts in both. It is added first: counters
// put on by an activation before combat would raise Ouroboroid's number
// further, and that much is not counted.

// combatGrown is theirs, seat's attackers on its next turn, with the
// counters its beginning-of-combat rows put on them; theirs itself when
// no row reaches them. A permanent in gone is not there. Copies: the view
// is not touched.
func (st *state) combatGrown(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	if !st.crackCombat || len(theirs) == 0 {
		return theirs
	}
	type row struct {
		src *protocol.CardView
		pp  *protocol.PurposeView
	}
	var printed, byPower []row
	mult, extra := 1, 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[c.InstanceID] }) {
			continue
		}
		if c.Purpose != nil {
			if c.Purpose.DoublesPlusOneCounters && mult < 8 {
				mult *= 2
			}
			extra += c.Purpose.ExtraPlusOneCounters
		}
		if st.combatRowsSpent(seat, c) {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			switch {
			case r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "your_combat":
			case r.Purpose.TeamCounters > 0:
				printed = append(printed, row{c, r.Purpose})
			case r.Purpose.TeamCountersSourcePower:
				byPower = append(byPower, row{c, r.Purpose})
			}
		}
	}
	if len(printed)+len(byPower) == 0 {
		return theirs
	}
	out := slices.Clone(theirs)
	for _, r := range append(printed, byPower...) {
		n := r.pp.TeamCounters
		if r.pp.TeamCountersSourcePower {
			n = r.src.Power
			for _, c := range out {
				if c.InstanceID == r.src.InstanceID {
					n = c.Power
				}
			}
		}
		if n <= 0 {
			continue
		}
		// The extra counters before the doubling: the creature's controller
		// orders the two replacements.
		n = (n + extra) * mult
		for i, c := range out {
			if c.CantHaveCounters || (r.pp.TeamSubtype != "" && !hasSubtypeWord(c, strings.ToLower(r.pp.TeamSubtype))) {
				continue
			}
			cp := *c
			cp.Power += n
			cp.Toughness += n
			out[i] = &cp
		}
	}
	return out
}

// combatRowsSpent reports whether src's beginning-of-combat rows have
// already resolved for the swing the crack-back reads: on its
// controller's own turn from the beginning of combat to its damage,
// unless a trigger of its is still on the stack.
func (st *state) combatRowsSpent(seat string, src *protocol.CardView) bool {
	active := st.view.Turn.ActiveSeat
	if active < 0 || active >= len(st.view.Seats) || st.view.Seats[active].ID != seat {
		return false
	}
	switch st.view.Turn.Step {
	case "begin_combat":
		return !slices.ContainsFunc(st.view.StackItems, func(it protocol.StackItemView) bool { return it.SourceCardID == src.InstanceID })
	case "declare_attackers", "declare_blockers", "first_strike_damage", "combat_damage":
		return true
	}
	return false
}
