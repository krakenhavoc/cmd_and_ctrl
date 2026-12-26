package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// shared_draw_punishers.go is Config.PriceSharedDrawPunishers (#8373): the
// bot's own shared-draw permanent whose punisher row hits every player who
// draws, its controller too, is priced with the life it takes.
//
// Spiteful Visions declares `draw_step_draws: 1` and an opponent_draw row
// with `drawer_loses_life: 1, drawer_any_player: true`: each player draws
// an extra card in their draw step and takes 1 for every card drawn.
// sharedDrawCastValue (#8309) charged the opponents' extra cards as gifts
// and added the card's own punisher only when it spares its controller,
// and firingRowYield skips a DrawerAnyPlayer row (#6610). So Visions was
// a Howling Mine, −1.60 in every one of its 28 windows in bot146's
// Endless Punishment games, and never cast.
//
// With the switch on, each live opponent draws 1+per cards a turn (the
// draw step's own card and the row's extras) over engineTurns turns and
// loses DrawerLosesLife for each, up to its life, at DamageToOpponent. The
// bot draws as many and pays the same, charged at once on LifeCostValue's
// curve, so a seat near DangerLife holds it. Cards drawn off the draw step
// (a cantrip, a loot) are taxed too and are not counted on either side.

// sharedDrawPunisherValue is what card c's every-drawer punisher rows take
// from the live opponents' draws over the window, less what the bot's own
// draws cost it. per is the cards each player draws from c's
// DrawStepDraws rows in a draw step. Zero with the switch off and for a
// card with no such row.
func (p *Policy) sharedDrawPunisherValue(st *state, c *protocol.CardView, per int) float64 {
	if !p.cfg.PriceSharedDrawPunishers || c == nil {
		return 0
	}
	loss := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_draw" && r.Purpose.DrawerAnyPlayer {
			loss += max(r.Purpose.DrawerLosesLife, 0)
		}
	}
	if loss <= 0 {
		return 0
	}
	taken := loss * (1 + max(per, 0)) * engineTurns
	v := 0.0
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated || e.CantLoseLife || e.Life <= 0 {
			continue
		}
		v += p.cfg.DamageToOpponent * float64(min(taken, e.Life))
	}
	if e := st.evals[st.me]; e != nil && !e.CantLoseLife {
		v -= st.w.LifeCostValue(e.Life, taken)
	}
	return v
}
