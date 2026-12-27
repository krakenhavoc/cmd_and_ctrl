package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_pick_mass.go is Config.GraveyardPickMassReturn (#9138): a
// search or a look that puts creature cards into the bot's graveyard
// prices each at its whole worth while the bot holds a mass return.
//
// graveyardPickValue prices a creature by what it adds over the best one
// already in the graveyard, and keeps graveyardPickBackup of the rest: a
// targeted reanimation returns one creature, so a second, smaller target
// is a backup. Living Death returns every creature card, and a mass
// return counted toward `ready` the same way. At seed 25520003 turn 13 a
// Syr Konrad seat holding Living Death, with Wurmcoil Engine, Butcher of
// Malakir, Warren Soultrader and Midnight Reaper already binned, had
// Entomb take Dread Return (5.96) over Sheoldred, the Apocalypse (1.97)
// and Gray Merchant of Asphodel (1.95).
//
// With the switch on, a mass return the bot can cast (in hand, or in its
// graveyard with a way to cast it from there) prices each creature card at
// its returned worth. What the spell costs the bot's own board and gives
// its opponents is priced when it is cast, not here.

// massReturnReady reports whether the bot holds a mass return of creature
// cards it can cast: one in hand, or one in its graveyard with an
// alternative cost (flashback).
func (st *state) massReturnReady(cfg Config) bool {
	if !cfg.GraveyardPickMassReturn || st.seat == nil {
		return false
	}
	for i := range st.seat.Hand.Cards {
		if massReturns(&st.seat.Hand.Cards[i]) {
			return true
		}
	}
	for i := range st.seat.Graveyard.Cards {
		if g := &st.seat.Graveyard.Cards[i]; massReturns(g) && len(g.AlternativeCosts) > 0 {
			return true
		}
	}
	return false
}

// massReturns reports whether c declares that it returns every creature
// card from graveyards to the battlefield (Living Death).
func massReturns(c *protocol.CardView) bool {
	return c != nil && !c.Unimplemented && c.Purpose != nil && c.Purpose.ReturnsGraveyardCreatures
}
