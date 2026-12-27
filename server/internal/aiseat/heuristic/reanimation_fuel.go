package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// reanimation_fuel.go is Config.FuelKeepsReanimationTargets (#7899): a
// creature card in the bot's own graveyard that its graveyard plans can
// bring back costs more as fuel than a card that does nothing there.
//
// fuelValue priced every graveyard card the bot can't cast from there at
// FuelIdle. So a creature card waiting for Reanimate and a spent Altar's
// Reap were the same fuel, and the enumerator, which orders payments by
// the same price, offered Woe Strider's escape sets with the creature
// cards first. All four escapes in bot66's 32 graveyard games tied, and
// the tie exiled Butcher of Malakir, Vile Entomber and Accursed Marauder
// from a deck holding Reanimate, Zombify, Dread Return and Living Death,
// while Altar's Reap, Damnation and Withering Torment stayed behind.
//
// The price is #7566's: graveyardPlanFor says whether the bot can bring
// a creature back now (a reanimation spell in hand or castable from the
// graveyard, a reanimating row on its battlefield: all of it), soon (one
// on its commander: half) or only later (a quarter), the shares an
// Entomb prices a creature by. Later is not nothing: in all four of the
// audit's escapes the deck's Reanimate, Zombify and Living Death were
// still in the library, which the bot can't see. A creature card costs
// reanimationFuelShare of its worth on the battlefield, times that
// share, on top of FuelIdle: enough to rank it above any card that does
// nothing in the graveyard, and not so much that a real escape or delve
// is refused for it.
//
// Off (the baseline and the arena's
// `heuristic-without:FuelKeepsReanimationTargets`) every such card is
// FuelIdle, as before.

// reanimationFuelShare is the share of a creature card's worth its
// reanimation plan keeps when a cost would exile it.
const reanimationFuelShare = 0.25

// reanimationFuel is what spending c, a card in a graveyard the bot
// can't cast from there, costs the bot's reanimation plans.
func (p *Policy) reanimationFuel(st *state, c *protocol.CardView) float64 {
	if !p.cfg.FuelKeepsReanimationTargets || c == nil || st.seat == nil || c.Owner != st.me || !isCreature(c) {
		return 0
	}
	if p.cfg.GraveyardLeaversWorthless && c.LeavesGraveyard {
		return 0
	}
	pl := st.graveyardPlanFor(p.cfg, nil)
	// #8543 (conditional_returns.go): and by what a Victimize in hand would
	// make of it.
	return reanimationFuelShare * max(pl.share*st.w.CreatureValue(c), p.conditionalReturnFuel(st, c))
}
