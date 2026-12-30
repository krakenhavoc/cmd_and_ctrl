package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// board_reanimator.go is Config.KeepBoardReanimationTarget (#7625): a
// creature card returned to hand is one fewer for the reanimation ability a
// permanent of the bot's has ready, as KeepReanimationTarget
// (return_aftermath.go) counts it for a spell in hand.
//
// judged-401bbda2-1038-s2: with one experience counter Meren returns a card
// to hand. She took Ghalta, which the bot could not cast next turn, though
// Liliana, Death's Majesty at six loyalty could put it onto the battlefield
// then, and left the Warren Soultrader the bot could cast.

// boardReanimationTargetLoss is the most any one reanimation ability the bot
// can activate next turn loses when graveyard card c goes to hand. It waits
// a turn in which an opponent can take the permanent or the card, so it
// counts for handTurnDiscount of what it is worth. An ability that asks for
// more than mana, a tap or loyalty (a sacrifice, counters) is not counted
// on, nor one that returns the card for a turn only.
func (p *Policy) boardReanimationTargetLoss(st *state, c *protocol.CardView) float64 {
	if !p.cfg.KeepBoardReanimationTarget {
		return 0
	}
	worst := 0.0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		r := st.reanimatingRow(b)
		if r == nil || r.Exhausted || r.CounterCostN > 0 {
			continue
		}
		if e := entryAt(r.Purpose, 0); e == nil || !e.Reanimates || e.ReanimatesForTurn || e.ReturnTerms != nil {
			continue
		}
		worst = max(worst, p.targetLoss(st, r.LegalTargets, c))
	}
	return handTurnDiscount * worst
}
