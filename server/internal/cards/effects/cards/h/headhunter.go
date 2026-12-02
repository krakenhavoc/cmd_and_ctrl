package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Headhunter — Creature — Human Cleric {1}{B}, 1/1 (Onslaught, S82 gap batch d045,
// #5610):
//
//	"Whenever this creature deals combat damage to a player, that player discards
//	 a card.
//	 Morph {B}"
//
// The damaged player is read off the damage event and chooses the card (CR 701.9a);
// an empty hand discards nothing. Morph is the keyword's face-down cast for {3}
// and the {B} turn-up.
//
// No simplification.
func init() {
	const name = "Headhunter"
	effects.Register(effects.Spec{
		OracleID:         "83578de7-5488-4952-af47-8fe966897210",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{B}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer, name+" — that player discards a card",
				func(g *game.Game, item *game.StackItem) error { return effects.DamagedPlayerDiscards(g, item, 1, name) }),
		},
	})
}
