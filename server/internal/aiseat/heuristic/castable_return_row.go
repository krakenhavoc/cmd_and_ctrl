package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// castable_return_row.go is Config.ReturnRowSkipsCastable (#7579):
// Phyrexian Reclamation's "{1}{B}, Pay 2 life: Return target creature card
// from your graveyard to your hand" at a card the bot can already cast from
// there.
//
// bot40's seed 7750109 turn 8 paid it for a Llanowar Elves and a Dregscape
// Zombie that Muldrotha let the bot cast where they were. The return bought
// no new card, and cost two mana and 2 life. The row now declares to_hand,
// so a row that does only that, with every pick castable from the graveyard
// (castableFromHere), ranks below the pass.

// returnsOnlyCastable reports whether an activation of row at targets only
// returns the bot's own graveyard cards to its hand, all of them castable
// from the graveyard now.
func (p *Policy) returnsOnlyCastable(st *state, row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if !p.cfg.ReturnRowSkipsCastable || row == nil || row.Modes != nil || row.Purpose == nil || row.Purpose.Targets == nil || len(targets) == 0 {
		return false
	}
	rest := *row.Purpose
	rest.Targets = nil
	if rest.Priced() {
		return false // it does something else as well
	}
	for _, e := range *row.Purpose.Targets {
		if e != (protocol.TargetPurposeView{Slot: e.Slot, ToHand: true}) {
			return false
		}
	}
	for _, t := range targets {
		c := st.graveyard[t.ID]
		if c == nil || c.Owner != st.me || !castableFromHere(c) {
			return false
		}
	}
	return true
}
