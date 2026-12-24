package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Greater Harvester — Creature — Horror {2}{B}{B}{B}, 5/6 (Darksteel, S82 OLD, #5605):
//
//	"At the beginning of your upkeep, sacrifice a permanent.
//	 Whenever this creature deals combat damage to a player, that player
//	 sacrifices two permanents of their choice."
//
// Both are edicts over every permanent (Molder Slug's upkeep sacrifice): at your upkeep
// you choose one of yours (the Harvester included; with one permanent you are not asked),
// and the damaged player chooses two of theirs, a player with fewer sacrificing what they
// have.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1e8f17ab-4616-44de-adfd-010882cfcd42",
		Name:         "Greater Harvester",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Greater Harvester — sacrifice a permanent", func(g *game.Game, item *game.StackItem) error {
				g.PlayerSacrificesForEffect(item.SourceCardID, item.Controller,
					effects.SacrificeSpec("a permanent", effects.Permanent()), "Greater Harvester — sacrifice a permanent")
				return nil
			}),
			effects.TriggerEdictOf(game.EdictEventTarget, effects.WheneverThisDealsCombatDamageToAPlayer("Greater Harvester — that player sacrifices two permanents of their choice",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || g.PlayerByIDForEffect(item.Trigger.Event.Target) == nil {
						return nil
					}
					g.PlayerSacrificesNForEffect(item.SourceCardID, item.Trigger.Event.Target,
						effects.SacrificeSpec("a permanent", effects.Permanent()), "Greater Harvester — sacrifice a permanent", 2)
					return nil
				})),
		},
	})
}
