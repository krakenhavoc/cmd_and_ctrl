package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_count_creatures.go is #9934's Config.SweepCountsCreatures: a
// sweep whose amount is the number of creatures on the battlefield.
//
// Chain Reaction deals X damage to each creature, where X is the number
// of creatures on the battlefield. No SweepCount named that count, so
// the card declared a partial destroy, an upper bound, and every reader
// took half of each creature whatever the board. In seed 14910101,
// round 7, the bot cast Abrade at a 5/5 Gonti token copy with its own
// Chain Reaction on the stack over 13 creatures: the copy kept half its
// price as a removal target and beat the Conversion Apparatus,
// Panharmonicon and Aetherworks Marvel the sweep leaves.
//
// The catalog now declares game.SweepCountCreaturesOnBattlefield, and
// creatureCountRead turns it into a fixed damage sweep at today's count,
// each player's creatures counted, which is what sweepRemoves (the stack
// reads, #7070's PriceStackSweeps among them) and countedSweeps (the
// bot's own cast) take. The count is the board as it stands: a creature
// that enters or leaves before the spell resolves moves it by one.
// With the switch off the sweep is read as before, a partial destroy of
// creatures.

// creaturesOnBattlefield is game.SweepCountCreaturesOnBattlefield.
const creaturesOnBattlefield = "creatures_on_battlefield"

// creatureCountRead is s read at the creatures on the battlefield when
// it counts them, else s itself. It never changes s.
func (st *state) creatureCountRead(s *protocol.SweepView) *protocol.SweepView {
	if s == nil || s.AmountCounted != creaturesOnBattlefield {
		return s
	}
	r := *s
	r.AmountCounted, r.CountSubtype, r.AmountIsX = "", "", false
	if !st.countsCreatures {
		r.How, r.Amount, r.Partial = "destroy", 0, true
		return &r
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		if isCreature(&st.view.Battlefield.Cards[i]) {
			n++
		}
	}
	r.Amount += n
	return &r
}
