package heuristic

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gain_lock.go is #7626's Config.ReadLifeGainLock: while the bot can't gain
// life (CR 119.7), a Food is worth next to nothing.
//
// The view says it on the seat (PlayerView.CantGainLife: Rampaging
// Ferocidon, Erebos, Skullcrack), and nothing in the heuristic read it. In
// judged-803493ee-2548-s2, under an opponent's Ferocidon, Trading Post's
// "Sacrifice an artifact: Draw a card" charged a Food its full board value
// and was worth -1.50, so the Food stayed on the board doing nothing.
//
// With the switch on and the bot's life gain locked, a noncreature token
// whose every ability sacrifices it and declares life gained and nothing
// else (food_life.go's Food row):
//
//   - costs lockedGainTokenCost when it is sacrificed to pay for something;
//   - is not eaten: its row is below the pass.
//
// Every other card, and every seat that can gain life, is priced as before.
// The position was captured before the Food row declared its life (#7080)
// and Trading Post's row its draw, so the frozen view stays a known miss.

// lockedGainTokenCost is what giving up such a token costs: the lock can
// end, when the permanent behind it leaves, so it is not quite free.
const lockedGainTokenCost = 0.15

// lockedGainToken reports whether c is such a token of the bot's, and the
// bot can't gain life now.
func (st *state) lockedGainToken(cfg Config, c *protocol.CardView) bool {
	if !cfg.ReadLifeGainLock || st.seat == nil || !st.seat.CantGainLife || c == nil || c.Controller != st.me ||
		!c.IsToken || len(c.ManaAbilities) > 0 || len(c.ActivatedAbilities) == 0 {
		return false
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind != "activated" {
			return false
		}
	}
	for i := range c.ActivatedAbilities {
		r := &c.ActivatedAbilities[i]
		if !isFoodRow(c, r) {
			return false
		}
		rest := *r.Purpose
		rest.LifeGain, rest.Answers = 0, nil
		if !reflect.DeepEqual(rest, protocol.PurposeView{}) {
			return false
		}
	}
	return true
}
