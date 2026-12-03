package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// vanguard_helpers.go — shared pieces of the vanguard cards (S82 seam
// S7-20, ADR 0232, batches f226–f227). A vanguard sits in its owner's
// command zone (game/vanguard.go): its statics, triggers and cost
// modifiers work from there with no zone declaration, and its activated
// abilities declare VanguardZone.

// VanguardZone is the zone a vanguard's activated abilities function
// from (CR 902.7).
var VanguardZone = []game.ZoneKind{game.ZoneCommand}

// ANontokenCreatureYouControlDied is "Whenever a nontoken creature you
// control dies": a nontoken creature that left the battlefield for its
// owner's graveyard under the source's controller's control.
func ANontokenCreatureYouControlDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && LeftUnderControlOf(ev, dead) == source.Controller && !IsToken(dead)
}

// NoNoncreatureSpellCastYetThisTurn passes while the CASTER has cast no
// noncreature spell this turn. With NoncreatureSpell() it is "the first
// noncreature spell <a player> casts each turn" (Heartwood Storyteller
// Avatar). The tally is bumped after a spell is priced, as
// NoCreatureSpellCastYetThisTurn says.
func NoNoncreatureSpellCastYetThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && q.Game.CastTallyFor(q.Controller).Noncreature == 0
	}
}
