package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_ability_fuel.go is Config.FuelKeepsGraveyardAbilities
// (#9054): a card in the bot's own graveyard with an ability that works
// from there (CR 113.6) costs more as fuel than a dead spell.
//
// fuelValue priced a graveyard card the bot can't cast from there at
// FuelIdle, plus reanimation_fuel.go's share for a creature card. A
// noncreature card whose own ability works from the graveyard got
// nothing more, so delve, escape and the other exile costs ate Bridge
// from Below like a spent instant. A creature with its own unearth,
// scavenge, embalm or encore got only its reanimation plan's share, the
// same as a vanilla creature card.
//
// The card is priced as a card the bot can still cast from there:
// FuelRecast of a card in hand plus what it does once it resolves. Its
// way back is its own, so the price is the larger of this and the
// reanimation share, never both. A row counts when it is
//
//   - one of the card's zone abilities, its own or granted: the
//     activated abilities the view stamps on a graveyard card (unearth,
//     scavenge, embalm, Reassembling Skeleton's return), or
//   - an ability row the view marks InGraveyard: a triggered or
//     activated row that functions from the graveyard (Bridge from
//     Below, Bloodghast's landfall return).
//
// An opponent's card is not the bot's to use, and a land keeps FuelFloor.
// Off (the baseline and `heuristic-without:FuelKeepsGraveyardAbilities`)
// every such card is FuelIdle plus its reanimation share, as before.

// graveyardAbilityFuel is what spending c, a nonland card in a graveyard
// the bot can't cast from there, costs the ability it has there.
func (p *Policy) graveyardAbilityFuel(st *state, c *protocol.CardView) float64 {
	if !p.cfg.FuelKeepsGraveyardAbilities || c == nil || st.seat == nil || c.Owner != st.me || isLand(c) || !worksFromGraveyard(c) {
		return 0
	}
	return p.cfg.FuelRecast * (st.w.Hand + max(p.resolvedValue(st, c), 0))
}

// worksFromGraveyard reports whether c, a card in a graveyard, has an
// ability that functions there.
func worksFromGraveyard(c *protocol.CardView) bool {
	if len(c.ZoneAbilities) > 0 {
		return true
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].InGraveyard {
			return true
		}
	}
	return false
}
