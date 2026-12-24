package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_walker_cost.go is Config.BlockKeepsWalkerAtCost (#7913, bot68):
// a block that keeps the bot's planeswalker prices the walker at no less
// than what it cost.
//
// walkerSaved (block_walker.go) prices the loyalty a block keeps at the
// walker's board value, and permanentValue gives every planeswalker the
// same flat part, Permanent, under its loyalty. An eight-mana Ugin was
// worth what a three-mana Oko was worth at the same loyalty, while a
// utility permanent has ADR 0126 §3's mana-value floor and a creature its
// body. In bot68's seed 6820002, turn 6, Wildsear, Scouring Maw (6/6)
// attacked Ugin, the Spirit Dragon on 6 loyalty (6.60). The animated
// Forest that could block it cost 6.45 to lose, and the bot let Ugin die.
//
// With the switch on, the walker a block keeps is priced with the floor
// under its flat part: the larger of Permanent and PermanentPerMana per
// point of its mana value. A walker of two mana or less is priced as
// before. Only the block reads it. Pricing every walker this way
// everywhere (the board evaluation, attacks, removal, loyalty costs)
// changed six strength-suite positions in bot68's first try.

// walkerCostFloor is what the mana-value floor adds to planeswalker w's
// value: 0 when the switch is off or the floor is below Permanent.
func (p *Policy) walkerCostFloor(st *state, w *protocol.CardView) float64 {
	if !p.cfg.BlockKeepsWalkerAtCost || w == nil {
		return 0
	}
	return max(0, st.w.PermanentPerMana*float64(manaValue(w.ManaCost, 0))-st.w.Permanent)
}
