package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// declared_removal_dooms.go is #8054's Config.DeclaredRemovalDooms: a
// creature an opponent's declared removal spell targets is lost for
// certain, so a sacrifice of it spends nothing the bot keeps.
//
// dyingAnyway read every opposing item that targets a creature at
// RemovalConfidence (0.80), because an undeclared targeted spell may be
// a pump. A sacrifice of the target then still paid a fifth of its
// price, and the bot let Go for the Throat take Metamorphosis Fanatic
// with Village Rites on offer (seed 8300103, turn 14), and Damn take
// Six beside Carrion Feeder. A spell that declares `remove` is no pump.
// A modal spell (its mode may be the pump), a bounce (the card comes
// back to hand) and a target whose entry declares a benefit keep
// RemovalConfidence, and so does an exile, which #6850's
// SacrificeExiledAnyway prices by the death it takes away
// (sacrifice_exiled.go).

// declaredRemovalAt reports whether an opponent's spell on the stack
// that isn't countered there targets permanent id and declares that it
// removes it.
func (st *state) declaredRemovalAt(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || !st.opposingThreat(it) || st.counteredOnStack(i) {
			continue
		}
		card := st.stack[it.SourceCardID]
		if !declaredRemovalSpell(card) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != id {
				continue
			}
			cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
			if e := castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode}); e != nil && declaredBenefit(e) {
				continue
			}
			return true
		}
	}
	return false
}

// declaredRemovalSpell reports whether card is a spell with no modes
// whose purpose declares `remove`, and no bounce or exile.
func declaredRemovalSpell(card *protocol.CardView) bool {
	if card == nil || card.Modes != nil || card.Purpose == nil {
		return false
	}
	pv := card.Purpose
	return pv.Declares("remove") && !pv.RemovesByBounce && !pv.RemovesByExile
}
