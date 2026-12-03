package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cyclopean Titan — Creature — Zombie Giant {4}{B}{B}{B}{B}, 8/4 (Mystery
// Booster 2 playtest, S82 gap7 f038, #6479):
//
//	"When Cyclopean Titan dies, two target lands become Swamps. Exile
//	 Cyclopean Titan.
//	 {3}, {T}: Tap target creature, then return Cyclopean Titan to its owner's
//	 hand."
//
// Cyclopean Giant's death trigger over two targets (ADR 0109 §1 decision 5): each
// land that is still a legal target as the ability resolves becomes a Swamp
// with no duration (CR 611.2a), pinned to that land (CR 400.7), then the Titan's
// card is exiled from the graveyard it died into. A trigger whose targets are
// all gone does not resolve at all (CR 608.2b), so the card then stays in the
// graveyard. The activated ability is Cyclopean Snare's: tap the creature, then
// the Titan returns to its owner's hand, only if the target was still legal.
//
// No simplification.
func init() {
	swamps := effects.F038EachTargetLandBecomesIndefinitely("Cyclopean Titan", "Swamp")
	death := effects.WhenThisDies("Cyclopean Titan — two target lands become Swamps, then exile this card",
		func(g *game.Game, item *game.StackItem) error {
			if err := swamps(g, item); err != nil {
				return err
			}
			return effects.ExileTarget{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
		})
	death.Targets = effects.TargetPermanent("two target lands", effects.Land()).WithCount(2, 2)
	effects.Register(effects.Spec{
		OracleID:     "31f59a3e-a040-451c-999e-1f60cb957c57",
		Name:         "Cyclopean Titan",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{death},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Tap target creature, then return Cyclopean Titan to its owner's hand.",
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.F038TapTargetThenReturnThis,
		}},
	})
}
