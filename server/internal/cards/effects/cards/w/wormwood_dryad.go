package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wormwood Dryad — Creature — Dryad {2}{G}, 3/1 (Time Spiral, #5596):
//
//	"{G}: This creature gains forestwalk until end of turn and deals 1 damage
//	 to you.
//	 {B}: This creature gains swampwalk until end of turn and deals 1 damage
//	 to you."
//
// Wormwood Treefolk's two rows at one damage (OldB857ThisGainsKeywordAndYouTakeDamage).
//
// No simplification.
func init() {
	row := func(cost, kw string) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   cost + ": This creature gains " + kw + " until end of turn and deals 1 damage to you.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost(cost),
			Effect:  effects.OldB857ThisGainsKeywordAndYouTakeDamage(kw, "Wormwood Dryad — "+kw+" until end of turn", 1),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "277bd0c7-2400-4c94-ba82-4c9472badb60",
		Name:         "Wormwood Dryad",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{row("{G}", "forestwalk"), row("{B}", "swampwalk")},
	})
}
