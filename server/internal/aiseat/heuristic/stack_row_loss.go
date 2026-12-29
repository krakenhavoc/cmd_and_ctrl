package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_row_loss.go is #10030, Config.StackRowsLoseEachOpponent.
//
// itemLossAtMe (stack_life_save.go, #7087) read a spell's damage and
// life loss to each opponent from the card's purposes, but a triggered
// or activated item only through its targeted entries. So Aurelia, the
// Law Above's five-attacker trigger (`DamageEachOpponent: 3`) read as 0
// at the bot on 4 life (#9987), and every reader of the stack's loss
// (DrawSavesFromLethal, fateful_hour.go, life_save_rows.go,
// counter_life_loss.go) saw nothing coming. With the switch on, an
// opponent's trigger or activation adds the each-opponent damage and life
// loss its row declares, as a spell's does: the triggered row the item's
// label names (or the chosen modes' purposes, #9690), the activated row
// itemLossAtMe has already found.

// rowEachLoss is the each-opponent damage and life loss the purposes ps
// of stack item it declare, before the team's multiplier: zero with
// Config.StackRowsLoseEachOpponent off.
func (st *state) rowEachLoss(it *protocol.StackItemView, ps []*protocol.PurposeView) int {
	if !st.rowLossEach {
		return 0
	}
	loss := 0
	for _, p := range ps {
		if p == nil {
			continue
		}
		loss += max(p.DamageEachOpponent, 0) + max(p.LoseLifeEachOpponent, 0)
		if p.LoseLifeEachOpponentX {
			loss += max(it.XValue, 0)
		}
	}
	return loss
}

// triggerLossPurposes is the declared purposes of triggered item it: its
// chosen modes' when it carries them, else the purpose of the source's
// triggered row it comes from (triggeredRowOf). The source may be in the
// graveyard by now (a dies trigger). Nil when neither decides.
func (st *state) triggerLossPurposes(it *protocol.StackItemView) []*protocol.PurposeView {
	if !st.rowLossEach {
		return nil
	}
	if len(it.ModePurposes) > 0 {
		return it.ModePurposes
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil {
		return nil
	}
	if r := triggeredRowOf(src, it); r != nil && r.Purpose != nil {
		return []*protocol.PurposeView{r.Purpose}
	}
	return nil
}
