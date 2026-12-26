package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_share_loss.go is Config.PriceLifeShareLoss (#8333): a permanent
// whose enters effect makes each player, its controller among them, lose
// a share of their life, rounded up (Purpose.EachPlayerLosesLifeShare).
//
// In bot138's seed 13820002 (round 9) the bot, at 16 life against one
// opponent at 26, had Dire Fleet Ravager's granted encore for its five
// mana: a hasty menace, deathtouch copy whose enters trigger takes 9 from
// the opponent and 6 from the bot. Its enters row declared nothing, so the
// encore was the copy's attack alone, +1.20, and Aetherborn Marauder from
// hand (+4.20) was cast instead. The card now declares the share, and with
// the switch on a cast, a return to the battlefield and each encore copy
// is worth, besides its body and attack:
//
//   - each opponent's loss at DamageToOpponent, and LethalBonus for an
//     opponent it kills (a seat at 1 life loses its last point);
//   - less the bot's own loss on its life curve (Weights.LifeCostValue),
//     so a loss that puts the bot in danger is priced as such.
//
// Each player's loss is a share of their own total, read before any is
// lost (CR 608.2c). Encore's copies enter at once, but their triggers
// resolve one at a time, so each copy takes its share of what the one
// before left.

// lifeShareLoss is the life a player at `life` loses to a 1/n share,
// rounded up: 0 at or below 0 life.
func lifeShareLoss(life, n int) int {
	if life <= 0 || n < 2 {
		return 0
	}
	return (life + n - 1) / n
}

// lifeShareLossValue prices `times` resolutions, one after another, of
// card's declared enters loss under the bot's control. Zero and "" with
// the switch off or no such declaration.
func (p *Policy) lifeShareLossValue(st *state, card *protocol.CardView, times int) (float64, string) {
	if !p.cfg.PriceLifeShareLoss || card == nil || card.Purpose == nil || card.Purpose.EachPlayerLosesLifeShare < 2 || times <= 0 {
		return 0, ""
	}
	n := card.Purpose.EachPlayerLosesLifeShare
	var v float64
	kills := 0
	for _, o := range st.opps {
		if o.Eliminated || o.CantLoseLife {
			continue
		}
		life := o.Life
		for range times {
			loss := lifeShareLoss(life, n)
			v += p.cfg.DamageToOpponent * float64(loss)
			life -= loss
		}
		if o.Life > 0 && life <= 0 {
			kills++
		}
	}
	if me := st.evals[st.me]; me != nil && !me.CantLoseLife {
		life, lost := me.Life, 0
		for range times {
			loss := lifeShareLoss(life, n)
			lost += loss
			life -= loss
		}
		v -= st.w.LifeCostValue(me.Life, lost)
	}
	if kills > 0 {
		return v + p.cfg.LethalBonus*float64(kills), fmt.Sprintf(" (each player loses 1/%d of their life, lethal)", n)
	}
	return v, ""
}
