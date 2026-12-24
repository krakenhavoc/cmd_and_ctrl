package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_creature_wait.go is bot52's Config.RampCreatureWaits, an
// extension of #7217's ActivationsWaitOffTurn (activation_wait.go).
//
// Seed 52014, turn 4 (m3c-tricky-terrain): the bot cast Sakura-Tribe
// Elder and sacrificed it at once in its precombat main for a basic that
// entered tapped. Its row costs no mana and no tap, so it works at
// instant speed: the land is the same tapped land in the end step before
// the bot's turn, and in between the Elder is a blocker (ADR 0041's
// "chump block, then ramp anyway"; block_salvage.go prices the block).
//
// So, with the switch on, such a row waits in the bot's own main phase
// while its creature is untapped, unless a landfall payoff is out or a
// landfall cast is on offer (fetchNeededNow). It is taken in the end step
// before the bot's turn (crackBeforeMyTurn), and in a block or in
// response to removal as before.

// rampCreatureRow reports whether row is a creature's own free sacrifice
// for lands that enter tapped and nothing else: Sakura-Tribe Elder's.
// A land's row is fetchRow's; a row with a tap or mana cost is not free.
func (st *state) rampCreatureRow(src *protocol.CardView, row *protocol.ActivatedAbilityView, ps purposeSet) bool {
	if src == nil || row == nil || !row.SacrificeSelf || row.TapCost || row.ManaCost != "" || src.Controller != st.me ||
		isLand(src) || !isCreature(src) || ps.lands <= 0 || ps.landsUntapped > 0 {
		return false
	}
	// The printed cost, the label's text before ": ", names no mana:
	// Burnished Hart's "{3}, Sacrifice …" is not free.
	if i := strings.Index(row.Label, ": "); i < 0 || strings.Contains(row.Label[:i], "{") {
		return false
	}
	rest := ps
	rest.lands = 0
	return !rest.hasAmounts() && len(ps.sweeps) == 0 && ps.impulse == 0 && ps.extraLands == 0
}

// rampCreature reports whether c has a rampCreatureRow.
func (st *state) rampCreature(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for i := range c.ActivatedAbilities {
		row := &c.ActivatedAbilities[i]
		if row.Purpose == nil {
			continue
		}
		var ps purposeSet
		ps.add(row.Purpose)
		if st.rampCreatureRow(c, row, ps) {
			return true
		}
	}
	return false
}

// stackSweepUnread reports whether an opponent's spell on the stack is a
// damage or -N/-N sweep whose class holds creature c and whose amount is
// a count taken as it resolves (Sweep.AmountCounted).
func (st *state) stackSweepUnread(c *protocol.CardView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || it.Controller == st.me {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			continue
		}
		for _, p := range stackItemPurposes(card, it) {
			s := p.Sweep
			if s == nil || s.AmountCounted == "" || (s.How != "damage" && s.How != "minus") || !sweepClassHolds(c, s.Matches) {
				continue
			}
			if s.OpponentsOnly && c.Controller == it.Controller {
				continue
			}
			return true
		}
	}
	return false
}
