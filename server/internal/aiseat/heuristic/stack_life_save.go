package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_life_save.go is #7087's second half, Config.LifeSaveReadsStack:
// the life the stack is about to take from the bot counts in
// DrawSavesFromLethal's test (attacker_save.go).
//
// DrawSavesFromLethal released a held draw instant whose declared X life
// gain (Sphinx's Revelation) keeps the bot alive through the combat
// damage coming at it. A burn spell or a drain aimed at the bot was not
// read, so at 2 life under an opponent's Lava Axe the Revelation was
// still held for the end step. With the switch on, the damage and life
// loss that opponents' items on the stack declare at the bot (a
// targeted entry's damage or life loss at its X, a spell's damage or
// life loss to each opponent) is added to the loss the gain must
// outlive. The bot's spell, cast now, resolves first. Nothing on the
// wire says the item will be countered or prevented, so this bets on it
// resolving, as stack_doom.go does.

// stackLossAtMe is the life the opponents' items on the stack declare
// the bot loses: damage and life loss aimed at it, and a spell's damage
// or life loss to each opponent.
func (st *state) stackLossAtMe() int {
	loss := 0
	for i := range st.view.StackItems {
		loss += st.itemLossAtMe(&st.view.StackItems[i])
	}
	return loss
}

// itemLossAtMe is the life one item on the stack declares the bot loses,
// zero for the bot's own item: stackLossAtMe's sum, one item at a time
// (counter_life_loss.go prices a counter by it, #8141).
func (st *state) itemLossAtMe(it *protocol.StackItemView) int {
	if it.Controller == st.me {
		return 0
	}
	// #9573: each-opponent loss comes off the team's life for each of its
	// players, and a teammate's spell takes none.
	times := st.eachLossOn(st.me, true)
	if st.sameLife(it.Controller, st.me) {
		times = 0
	}
	loss := 0
	var entry func(ref protocol.TargetRefView) *protocol.TargetPurposeView
	switch it.Kind {
	case "spell":
		card := st.stack[it.SourceCardID]
		if card == nil {
			return 0
		}
		cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
		entry = func(ref protocol.TargetRefView) *protocol.TargetPurposeView {
			return castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
		}
		for _, p := range stackItemPurposes(card, it) {
			loss += times * (p.DamageEachOpponent + p.LoseLifeEachOpponent)
			if p.LoseLifeEachOpponentX {
				loss += times * max(it.XValue, 0)
			}
		}
	case "activated":
		_, row := st.stackItemRow(it)
		if row == nil {
			return 0
		}
		entry = func(ref protocol.TargetRefView) *protocol.TargetPurposeView { return rowTargetEntry(row, ref.Slot) }
		loss += times * st.rowEachLoss(it, []*protocol.PurposeView{row.Purpose})
	case "triggered":
		loss += times * st.rowEachLoss(it, st.triggerLossPurposes(it))
		_, trig := st.stackItemTrigger(it)
		if trig == nil {
			return loss
		}
		entry = func(ref protocol.TargetRefView) *protocol.TargetPurposeView { return entryAt(trig, ref.Slot) }
	default:
		return 0
	}
	for _, ref := range it.Targets {
		if ref.Kind != "player" || !st.sameLife(ref.ID, st.me) {
			continue
		}
		if e := entryAtX(entry(ref), it.XValue, false); e != nil {
			loss += max(e.Damage, 0) + max(e.LifeLoss, 0)
			if e.DamageIsEventAmount && st.rowLossEach {
				// #10231: "that much damage" (Brash Taunter) is the
				// event's amount, which the item carries.
				loss += max(it.EventDamage, 0)
			}
		}
	}
	return loss
}

// lossKills reports whether the life the bot is about to lose kills it
// with gain more life: the stack's loss, and with combat the combat
// damage coming at it (attacker_save.go), or one commander's damage.
func (st *state) lossKills(combat bool, stackLoss, gain int) bool {
	dmg := stackLoss
	if combat {
		c, cmdr := st.incomingCombatDamage(nil)
		if cmdr {
			return true
		}
		dmg += c
	}
	return st.myEval != nil && !st.myEval.CantLoseLife && dmg > 0 && dmg >= st.myEval.Life+gain
}
