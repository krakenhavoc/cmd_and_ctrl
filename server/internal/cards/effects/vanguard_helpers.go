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

// ANontokenCreatureYouControlDealtCombatDamageToAnOpponent is "Whenever a
// nontoken creature you control deals combat damage to an opponent"
// (Higure, the Still Wind Avatar): one trigger per creature that dealt it.
func ANontokenCreatureYouControlDealtCombatDamageToAnOpponent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
		return false
	}
	p := g.PlayerByIDForEffect(ev.Target)
	if p == nil || !PlayerIsAnOpponent(g, source.Controller, p.ID) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsCreature() && c.Controller == source.Controller && !IsToken(c)
}

// ANontokenCreatureEnteredUnderYourControl is "Whenever a nontoken
// creature you control enters" (Flametongue Kavu Avatar).
func ANontokenCreatureEnteredUnderYourControl(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
	if !CreatureEnteredUnderYourControl(ev, source, ch, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && !IsToken(c)
}
