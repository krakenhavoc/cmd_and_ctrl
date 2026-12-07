package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// "The Ignoble Serpent" — Legendary Creature — Serpent Noble {5}{B}{G}{U}, 7/9
// (Nauctis Commander, #6479):
//
//	"At the beginning of your first upkeep, if "The Ignoble Serpent" is in
//	 your command zone, mill four cards.
//	 At the beginning of your end step, return target sea monster creature
//	 card from your graveyard to the battlefield. (Krakens, Leviathans,
//	 Octopuses, Serpents, and Whales are sea monsters.)"
//
// The first ability works from the command zone (Zones), as Mr. Wiggles'
// eminence does: it watches your upkeep only while the card is there, and the
// intervening "if" (CR 603.4) asks again as the trigger resolves, so a
// Serpent cast in response mills nothing. "Your first upkeep" is the upkeep of
// your first turn. The second is an ordinary battlefield trigger whose target
// is a creature card with one of the five sea-monster subtypes the reminder
// names, read through the card's types in the graveyard; it comes back under
// its owner's control, which is you.
//
// No simplification.
func init() {
	first := effects.InterveningIf(effects.CondBoard{
		Name: "it is your first upkeep and \"The Ignoble Serpent\" is in your command zone",
		Test: func(ctx *effects.Context) bool {
			return ignobleSerpentInCommandZone(ctx.Game, ctx.Controller(), ctx.Source())
		},
	}, effects.AtYourUpkeep("\"The Ignoble Serpent\" — mill four cards", effects.Do(effects.MillCards{N: 4})))
	when := first.AppliesTo
	first.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return source != nil && ignobleSerpentInCommandZone(g, source.Controller, source.InstanceID) &&
			(when == nil || when(ev, source, lki, g))
	}
	first.Zones = []game.ZoneKind{game.ZoneCommand}
	effects.Register(effects.Spec{
		OracleID:     "71112e61-a9af-47a9-9798-5bace5b2886c",
		Name:         "\"The Ignoble Serpent\"",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			first,
			effects.Targeting(
				effects.AtYourEndStep("\"The Ignoble Serpent\" — return target sea monster creature card from your graveyard to the battlefield",
					effects.SheoldredReanimate),
				effects.TargetCardInGraveyard("target sea monster creature card from your graveyard",
					effects.YouOwn(), effects.Creature(), effects.AnySubtype(ignobleSerpentSeaMonsters...))),
		},
	})
}

// ignobleSerpentSeaMonsters are the subtypes the reminder text names.
var ignobleSerpentSeaMonsters = []string{"Kraken", "Leviathan", "Octopus", "Serpent", "Whale"}

// ignobleSerpentInCommandZone is "it is your first upkeep and this card is in
// your command zone".
func ignobleSerpentInCommandZone(g *game.Game, you, source uuid.UUID) bool {
	if g.TurnsBegunFor(you) != 1 {
		return false
	}
	z := g.FindCardZoneForEffect(source)
	if z == nil || z.Kind != game.ZoneCommand {
		return false
	}
	c, ok := g.LookupCardForEffect(source)
	return ok && c.Owner == you
}
