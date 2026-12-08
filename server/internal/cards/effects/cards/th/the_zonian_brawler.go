package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Zonian Brawler — Legendary Creature — Zonian Gamer {2}{R}{G}, 4/4
// (Unknown Event playtest, S82 seam S10-20, #6479):
//
//	"If The Zonian Brawler is your commander, your minimum deck size is 60
//	 and your starting life total is 30. (That's right, you're playing
//	 Brawl!)
//	 Whenever a fighting or biting creature you control deals lethal damage
//	 to a creature, create a Food token and draw a card. (Biting is when a
//	 creature deals damage equal to its power to another creature.)"
//
// Built on owner answer Q27 (a) (s82/GAP10PLAN.md, docs/rulings/un-readings.md):
// a fighting or biting creature is one dealing damage because a fight or bite
// effect told it to (Event.DamageCause, game/damage_cause.go), and combat damage
// does not count; the commander rule sets the starting life total to 30 and the
// minimum deck size to 60 in place of Commander's numbers (the deck checker
// reads the oracle text, deck/commander_deck_rules.go; the game reads
// ConspiracyPregame.CommanderStartingLife and CommanderMinDeckSize).
//
// "Deals lethal damage" is Event.Lethal: the damage was at least the
// creature's toughness less the damage already marked on it (CR 120.6), any
// nonzero amount from a deathtouch source. "You control" is read as the damage
// is dealt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6312866b-df78-4a07-8279-0b9a24c051b3",
		Name:            "The Zonian Brawler",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats: []string{
			"A fighting or biting creature is one a fight or bite effect told to deal damage, so combat damage does not count, and as your commander it sets your starting life to 30 and your minimum deck size to 60.",
		},
		Pregame: &game.ConspiracyPregame{CommanderStartingLife: 30, CommanderMinDeckSize: 60},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, AFightingOrBitingCreatureYouControlDealtLethalDamage,
				"The Zonian Brawler — create a Food token and draw a card",
				effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1}, effects.DrawCards{N: 1})),
		},
	})
}

// AFightingOrBitingCreatureYouControlDealtLethalDamage is "whenever a fighting
// or biting creature you control deals lethal damage to a creature" (The
// Zonian Brawler, owner reading Q27): a noncombat damage event the engine
// tagged with a fight or bite cause (only a creature dealing damage to another
// creature is), that was lethal, whose source this ability's controller
// controls.
func AFightingOrBitingCreatureYouControlDealtLethalDamage(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || !ev.Lethal || ev.Combat {
		return false
	}
	if ev.DamageCause != game.DamageCauseFight && ev.DamageCause != game.DamageCauseBite {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	if !ok || !effects.OnBattlefield(g, ev.Source) {
		return false
	}
	return c.Controller == source.Controller
}
