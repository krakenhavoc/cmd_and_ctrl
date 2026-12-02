package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riptide Pilferer — Creature — Merfolk Rogue {1}{U}, 1/1 (Planar Chaos, #5595,
// S82 gap batch d084):
//
//	"Whenever this creature deals combat damage to a player, that player discards
//	 a card.
//	 Morph {U} (You may cast this card face down as a 2/2 creature for {3}. Turn
//	 it face up any time for its morph cost.)"
//
// Blazing Specter's combat-damage discard (the player it hit, one card of their
// choice) and Riptide Survivor's morph with its own cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d3e40d26-1687-4cb4-9ff8-4c4421f09e53",
		Name:             "Riptide Pilferer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Riptide Pilferer — that player discards a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DiscardOne(g, item, item.Trigger.Event.Target)
				}),
		},
	})
}
