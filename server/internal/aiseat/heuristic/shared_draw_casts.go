package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// shared_draw_casts.go is Config.PriceSharedDrawCasts (#8309): the
// bot's own cast of a permanent that gives every player a card in their
// draw step is priced for the opponents it feeds too.
//
// #7974 declared such a row's DrawStepDraws (Howling Mine, Dictate of
// Kruphix, Kami of the Crescent Moon, Rites of Flourishing, Font of
// Mythos, Nekusar), and #7717 (shared_draw_engines.go) reads it from the
// other side: an opposing Mine is a worse removal target because the bot
// loses its own card with it. The bot's own cast still took the flat
// permanent price, which stands for what the permanent gives its
// controller: Howling Mine at +0.60, Rites of Flourishing at +1.40. At a
// four-seat table every one of the three opponents draws as many cards as
// the bot does. In bot135's seed 13500100 the Morska seat cast Howling
// Mine on turn 2 with nothing else to do, and each opponent drew a card a
// turn off it for the rest of the game.
//
// With the switch on, each live opponent's cards over the bot's next
// engineTurns turns (one draw step each a turn, the window
// engine_yield.go counts an opponent_draw row over) are a gift, priced by
// giftsValue at the opposition weights, as symmetric_draw.go prices
// Temple Bell's card for each of them. The gift carries the bot's own
// triggers on those cards (#7681: Smothering Tithe, Consecrated Sphinx),
// and the bot's per-draw punishers take their life from each of those
// draws (#6724's ownPunisherDrain, and the card's own opponent_draw row,
// Nekusar's 1). So with no payoff out the bot holds a Mine at a
// multiplayer table, and with its own Sheoldred or Nekusar it casts it.
//
// The flat price is left as it is: the bot's own extra card is what it
// already stands for. Off (BaselineConfig and
// `heuristic-without:PriceSharedDrawCasts`) the cast is priced as before.

// sharedDrawCastValue is what the opponents' cards from permanent c's
// DrawStepDraws rows cost the bot (a negative), less what its punishers
// take from them. Zero with the switch off, for a card that declares no
// such row, and for one cast by no player (no live opponent).
func (p *Policy) sharedDrawCastValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceSharedDrawCasts || c == nil || c.Unimplemented || st.view == nil || st.seat == nil {
		return 0
	}
	per, own := 0, 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		per += r.Purpose.DrawStepDraws
		if r.Purpose.Fires == "opponent_draw" && !r.Purpose.DrawerAnyPlayer {
			own += r.Purpose.DrawerLosesLife
		}
	}
	if per <= 0 {
		return 0
	}
	cards := per * engineTurns
	gifts := map[string]*giftAmounts{}
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		gifts[id] = &giftAmounts{draws: cards}
	}
	if len(gifts) == 0 {
		return 0
	}
	v := p.giftsValue(st, gifts, c) + p.ownPunisherDrain(st, cards) + p.sharedDrawPunisherValue(st, c, per)
	// #10440 (shared_draw_clock.go): its own cards under the library clock.
	v += p.sharedDrawClockCost(st, per)
	if own > 0 {
		// Its own punisher row, which isn't on the battlefield yet for
		// ownPunisherDrain to read.
		for id := range gifts {
			e := st.evals[id]
			if e.CantLoseLife || e.Life <= 0 {
				continue
			}
			v += p.cfg.DamageToOpponent * float64(min(own*cards, e.Life))
		}
	}
	return v
}
