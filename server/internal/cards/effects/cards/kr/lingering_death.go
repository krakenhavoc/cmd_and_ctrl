package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lingering Death — Enchantment — Aura {1}{B} (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Enchant creature
//	 At the beginning of the end step of enchanted creature's controller, that
//	 player sacrifices that creature."
//
// Aggression's end-step watch on the enchanted creature's controller's end step;
// the sacrifice is of the creature the Aura is attached to as the ability
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53463d3d-fa97-46fb-a73b-35bb0e0dac72",
		Name:         "Lingering Death",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictEventActor, effects.On(game.EventBeginEndStep, effects.EndStepOfEnchantedCreaturesControllerB829,
				"Lingering Death — that player sacrifices that creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					host, ok := effects.EnchantedCreatureAsItResolves(ctx)
					if !ok || !effects.OnBattlefield(g, host) {
						return nil
					}
					return effects.SacrificePermanent{Target: host}.Apply(ctx)
				})),
		},
	})
}
