package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_finish.go is Config.SweepFinishesDamage (judged58, #3615): a
// declared damage pick at an opposing creature, read against a sweep
// already on the stack.
//
// judged58's seed 8058105 (table 1, round 6) had Toxic Deluge (X = 7) on
// the stack under Valgavoth, Harrower of Souls' own trigger, "put a +1/+1
// counter on Valgavoth and draw a card". The trigger resolves first, so
// Valgavoth meets the -7/-7 as an 8/8 and lives as a 1/1. The bot held a
// doomed Walking Ballista with one counter left. One ping at Valgavoth
// before the Deluge resolves kills it: the damage stays marked (CR 120.6)
// and the 1/1 left over has lethal damage on it (CR 704.5g). The bot
// priced the ping as 1 damage at a 7/7, chip damage worth nothing, and
// pinged a player instead.
//
// With the switch, damageCardValue reads every spell on the stack that
// declares a creature sweep by -N/-N ("minus") or by damage, with the
// spell's announced X for an X sweep:
//
//   - the creature's toughness first takes the +1/+1 counters that
//     triggers above the sweep put on it (a trigger's SourceCounters, on
//     a row whose source is the creature), since those resolve first;
//   - a minus sweep then takes N from its toughness, and a damage sweep
//     adds N to the pick's damage;
//   - a creature the sweep already kills is worth nothing more, and a
//     creature it leaves alive is killed by the pick when the pick's
//     damage reaches what is left.
//
// The read bets on the stack resolving, as stack_doom.go does. Off (the
// baseline), the sweep is not read and the ping is priced against the
// creature as it stands.

// stackSweepLeaves is what the creature sweeps on the stack leave of
// opposing creature c: after is c with the toughness a minus sweep leaves
// it (nil when a sweep already kills it), and dmg the damage the damage
// sweeps deal it. ok is false when no sweep on the stack reaches c.
func (st *state) stackSweepLeaves(c *protocol.CardView) (after *protocol.CardView, dmg int, ok bool) {
	if c == nil || !isCreature(c) {
		return nil, 0, false
	}
	items := st.view.StackItems
	toughness := c.Toughness
	minus := 0
	found := false
	for i := range items {
		it := &items[i]
		if it.Kind != "spell" {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			continue
		}
		for _, pp := range stackItemPurposes(card, it) {
			s := pp.Sweep
			if s == nil || (s.How != "minus" && s.How != "damage") || s.AmountCounted != "" || s.Partial {
				continue
			}
			if s.OpponentsOnly && c.Controller == it.Controller {
				continue
			}
			if !sweepClassHolds(c, s.Matches) {
				continue
			}
			n := s.Amount
			if s.AmountIsX {
				n = it.XValue
			}
			if n <= 0 {
				continue
			}
			if !found {
				// The growth that resolves before the first sweep.
				toughness += st.pendingSourceGrowth(c, i+1)
			}
			found = true
			if s.How == "minus" {
				minus += n
			} else if !hasKeyword(c, "indestructible") {
				dmg += st.sweepDamageTo(c, n) // #9175 (doubled_pick.go)
			}
		}
	}
	if !found {
		return nil, 0, false
	}
	left := *c
	left.Toughness = toughness - minus
	if left.Toughness <= 0 || (dmg > 0 && damageKills(nil, &left, dmg)) {
		return nil, 0, true
	}
	return &left, dmg, true
}

// pendingSourceGrowth is the +1/+1 counters the triggered items from
// index from up the stack (they resolve before the item below them) put
// on their own source c, by the SourceCounters their rows declare.
func (st *state) pendingSourceGrowth(c *protocol.CardView, from int) int {
	if c.CantHaveCounters {
		return 0
	}
	n := 0
	items := st.view.StackItems
	for i := from; i < len(items); i++ {
		it := &items[i]
		if it.Kind != "triggered" || it.SourceCardID != c.InstanceID {
			continue
		}
		label := strings.ToLower(it.Label)
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.SourceCounters <= 0 || r.Label == "" {
				continue
			}
			if strings.HasSuffix(label, strings.ToLower(r.Label)) {
				n += r.Purpose.SourceCounters
				break
			}
		}
	}
	return n
}
