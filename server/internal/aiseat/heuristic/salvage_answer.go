package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_answer.go is Config.SalvageYieldsToOwnAnswer (#3615 data31):
// SalvageDoomedOwn (#7206) prices Pongify at the bot's own permanent that
// an opponent's removal on the stack takes at the token it leaves, because
// the permanent is lost either way. It is not lost when the bot itself can
// counter that removal.
//
// data31 found it in wide 53101 B, turn 4 (roll-up 34, one of its eight
// pin-ward flips): current2's Assassin's Trophy aimed at current0's
// commander Yuriko, the Tiger's Shadow. current0 held Arcane Denial and
// Counterspell (+2.51 each) and cast Pongify at its own Yuriko (+3.15),
// trading its commander for a 3/3 Ape and a tax step. Roll-up 33 countered
// the Trophy and won the game.
//
// So a salvage of the bot's own commander waits while a cast on offer in
// this window targets the removal's spell and nothing else: what the
// counter is worth is priced as a counter (counter_threat.go), and
// Pongify at the commander goes back to the loss it is while the
// commander can still be kept. A counter is read the way keepsCounter and
// counterAtMe read one: a cast whose every target is that spell on the
// stack.
//
// It is the commander only. A salvaged commander goes to the command zone
// and costs a tax step, and the loss price caps it at the tax and its
// power, which undercounts the deck's engine. An ordinary creature keeps
// #7206's comparison of the two prices: in the head to head's 311012
// (table atraxa-superfriends, dimir-ninjas, esper-control,
// mono-black-aristocrats), a first cut that yielded for every permanent
// took Swan Song (+2.84, a 2/2 Bird for the Downfall's caster) over
// Rapid Hybridization at its own Prosperous Thief (+3.15) and lost the
// deal in both seatings.

// canCounterItem reports whether a cast on offer in this window targets
// stack item it's spell, and only it.
func (st *state) canCounterItem(it *protocol.StackItemView) bool {
	if it == nil || it.Kind != "spell" || st.stack[it.SourceCardID] == nil {
		return false
	}
	for _, m := range st.landChoices {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.InstanceID == "" || st.mine[cp.InstanceID] == nil {
			continue
		}
		targets := spellTargets(castFaceOf(st.castSource(cp.InstanceID), cp.Face), cp)
		if len(targets) == 0 {
			continue
		}
		all := true
		for _, t := range targets {
			if t.Kind != "card" || t.ID != it.SourceCardID {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}
