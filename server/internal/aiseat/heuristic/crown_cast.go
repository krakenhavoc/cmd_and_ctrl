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
//
// #8332, Config.PriceInitiativeCasts: the initiative is the other crown
// #7225 prices an attack by (crownsHeld), and 18 initiative cards'
// "When this enters, you take the initiative" (Purpose.TakesInitiative)
// was read nowhere, so Undermountain Adventurer was a bare 3/4 for five.
// The cast is priced at CrownCards cards while the bot doesn't hold the
// initiative. Taken again it ventures again (CR 726.5), which
// initiative_retake.go prices under Config.PriceInitiativeRetakes.

// crownCastValue is what c's enters crowns are worth: CrownCards cards for
// each one the bot doesn't hold, and nothing for one it holds.
func (p *Policy) crownCastValue(st *state, c *protocol.CardView) float64 {
	if c == nil || c.Unimplemented || st.view == nil {
		return 0
	}
	monarch := p.cfg.PriceCrownCasts && st.view.Monarch != st.me
	initiative := p.cfg.PriceInitiativeCasts && st.view.Initiative != st.me
	// #8338 (initiative_retake.go): the holder taking it again ventures.
	retake := p.cfg.PriceInitiativeCasts && st.view.Initiative == st.me && p.cfg.PriceInitiativeRetakes
	if !monarch && !initiative && !retake {
		return 0
	}
	v := 0.0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !r.Enters || r.Purpose == nil {
			continue
		}
		if monarch && r.Purpose.BecomesMonarch {
			v += p.cfg.CrownCards * st.w.Hand
			monarch = false
		}
		if initiative && r.Purpose.TakesInitiative {
			v += p.cfg.CrownCards * st.w.Hand
			initiative = false
		}
		if retake && r.Purpose.TakesInitiative {
			v += p.initiativeRetakeValue(st)
			retake = false
		}
	}
	return v
}
