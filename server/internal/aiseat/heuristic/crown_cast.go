package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crown_cast.go is #8104's Config.PriceCrownCasts: a permanent whose
// enters row makes its controller the monarch (Purpose.BecomesMonarch)
// is priced with the crown it takes.
//
// Court of Locthwain was offered 20 times in judged72's two
// otc-grand-larceny seat-games and never cast. Its "You become the
// monarch" row declared nothing, so the cast was an enchantment's flat
// +2.00, below a land drop or a 3-mana creature on every turn (seed
// 7272203, heuristic1, rounds 4–9). The monarch draws a card at each of
// its end steps until combat damage takes the crown. #7225 prices that
// crown as Config.CrownCards cards when an attack takes it
// (crown_attack.go); a cast that takes it is priced the same way here.
//
// A bot that is already the monarch gains nothing (CR 725.3: becoming it
// again is no change). Off, the row is left out, as before.

// crownCastValue is what c's enters crown is worth: CrownCards cards
// while the bot is not the monarch, and nothing once it is.
func (p *Policy) crownCastValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceCrownCasts || c == nil || c.Unimplemented || st.view == nil || st.view.Monarch == st.me {
		return 0
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Enters && r.Purpose != nil && r.Purpose.BecomesMonarch {
			return p.cfg.CrownCards * st.w.Hand
		}
	}
	return 0
}
