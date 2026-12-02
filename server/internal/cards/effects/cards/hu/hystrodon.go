package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hystrodon — Creature — Beast {4}{G}, 3/4 (Onslaught, S82 gap batch d045, #5610):
//
//	"Trample
//	 Whenever this creature deals combat damage to a player, you may draw a card.
//	 Morph {1}{G}{G}"
//
// The "may" is asked as the trigger resolves (CR 603.5). Morph is the keyword's
// face-down cast for {3} and the {1}{G}{G} turn-up.
//
// No simplification.
func init() {
	const name = "Hystrodon"
	effects.Register(effects.Spec{
		OracleID:         "17191fa9-e956-4f46-b541-465790125b6b",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{G}{G}")},
		Purpose:          game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer, name+" — you may draw a card",
				effects.Do(effects.DrawCards{N: 1})), name+" — draw a card?", 1),
		},
	})
}
