package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_pick_worth.go is Config.GraveyardPickReturnedWorth (#8158): a
// search or a look that puts a creature card into the bot's graveyard for
// its reanimation plans prices the card as the reanimation will, by what
// it does when it lands, not by its body alone.
//
// #7566 priced an Entomb pick at the creature's Weights.CreatureValue:
// power, toughness, keywords and ability rows. The reanimation spell that
// then returns it prices the same card with returnedPermanentValue
// (#6699): its enters effect, its drain, its engine's yield and its
// landing ability. So the two disagreed about the deck's best target. In
// bot108's Karador games Vile Entomber, with Exhume and Victimize in hand
// and the last opponent at 11, ranked Ghalta, Stampede Tyrant (8.07) over
// Gray Merchant of Asphodel, whose devotion drain its reanimation prices
// at 33.42 against a body of 3.80. With two opponents holding five
// creatures, it ranked Razaketh over Noxious Gearhulk and Massacre Wurm.
//
// The worth is the bot's own: the best creature already in its graveyard
// (graveyardPlan.best) is read the same way, so a pick is still priced by
// what it adds over the target it already has. A static ability (Elesh
// Norn's -2/-2) is still its body, as it is on the reanimation.
//
// Off (the baseline and the arena's
// `heuristic-without:GraveyardPickReturnedWorth`) a creature is its body,
// as before.

// graveyardPlanOf is graveyardPlanFor with Config.GraveyardPickReturnedWorth's
// worth for each creature card.
func (p *Policy) graveyardPlanOf(st *state, ch *protocol.PendingChoiceView) graveyardPlan {
	pl := st.graveyardPlanFor(p.cfg, ch)
	if !p.cfg.GraveyardPickReturnedWorth || st.seat == nil {
		return p.withConditionalReturns(st, ch, pl)
	}
	pl.worth = func(c *protocol.CardView) float64 { return p.returnedPermanentValue(st, c) }
	pl.best = 0
	for i := range st.seat.Graveyard.Cards {
		if g := &st.seat.Graveyard.Cards[i]; isCreature(g) {
			pl.best = max(pl.best, pl.worth(g))
		}
	}
	return p.withConditionalReturns(st, ch, pl)
}
