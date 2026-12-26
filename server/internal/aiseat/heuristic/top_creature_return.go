package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// top_creature_return.go is Config.PriceTopCreatureReturns (#8541):
// Corpse Dance and Shallow Grave return the top creature card of their
// controller's graveyard to the battlefield with haste, and exile it at
// the beginning of the next end step.
//
// The cards declared only `combat_grant` and `makes_blocker`, so the cast
// was a flat +0.60 (Corpse Dance) or +0.10 (Shallow Grave) whatever the
// graveyard held: on seed 19400012 the bot cast Corpse Dance on turns 2, 4
// and 6 with no creature card in its graveyard, for nothing, and with
// Noxious Gearhulk on top on seed 19400011 it was the same +0.60. They now
// declare Purpose.ReturnsTopCreatureForTurn. With the switch on:
//
//   - with no creature card in the bot's graveyard the spell does nothing
//     (the card is found as it resolves), so the cast is declined at
//     emptyReturnValue, as a return of an empty graveyard is
//     (own_graveyard_return.go);
//   - otherwise the cast adds what the top creature card does for the
//     turn, as Whip of Erebos's one-turn return is priced
//     (reanimate_engine.go): its hasty attack this turn, its enters
//     effect and enters removal, the bot's own creature-enter payoffs,
//     and a block that stops a lethal commander. Not the permanent it
//     keeps: it is exiled at the next end step.
//
// The top is the last creature card in the zone: the wire lists a
// graveyard oldest first (CR 404.2 keeps its order).
//
// Off (the baseline and `heuristic-without:PriceTopCreatureReturns`) the
// cast keeps its flat price.

// topCreatureReturn reports whether c declares a one-turn return of the
// top creature card of its controller's graveyard and the switch reads
// it, and the card it would return now (nil when there is none).
func (p *Policy) topCreatureReturn(st *state, c *protocol.CardView) (*protocol.CardView, bool) {
	if !p.cfg.PriceTopCreatureReturns || c == nil || c.Unimplemented || c.Purpose == nil || !c.Purpose.ReturnsTopCreatureForTurn || st.seat == nil {
		return nil, false
	}
	cards := st.seat.Graveyard.Cards
	for i := len(cards) - 1; i >= 0; i-- {
		if g := &cards[i]; g.InstanceID != c.InstanceID && isCreature(g) {
			return g, true
		}
	}
	return nil, true
}

// topCreatureTurnValue is what the creature g does for the turn it is
// back with haste.
func (p *Policy) topCreatureTurnValue(st *state, g *protocol.CardView) float64 {
	v := p.hasteAttackValue(st, withKeyword(g, "haste")) + p.entersValue(st, g, cardPurpose(g)) +
		p.enterRemovalValue(st, entersRemoves(g)) + p.reanimatedBlockerValue(st, g)
	if p.cfg.ReturnsPayEnters {
		v += st.creatureEnterPayoff(p.cfg)
	}
	return v
}
