package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fatal Mutation — Enchantment — Aura {B} (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Enchant creature
//	 When enchanted creature is turned face up, destroy it. It can't be
//	 regenerated."
//
// A trigger on the turned-face-up event of the permanent the Aura is attached to;
// the destruction ignores regeneration (CR 701.19c). "It" is the creature that was
// turned face up, wherever the Aura is by then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26d3077f-ad1f-47fb-a96d-8aac4bdef8a3",
		Name:         "Fatal Mutation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTurnedFaceUp, effects.OldD028EnchantedCreatureIsTurnedFaceUp,
				"Fatal Mutation — destroy it; it can't be regenerated",
				func(g *game.Game, item *game.StackItem) error {
					turned, ok := effects.TriggeringObjectStillHere(g, item)
					if !ok {
						return nil
					}
					return effects.DestroyTarget{Target: turned, CantBeRegenerated: true}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
