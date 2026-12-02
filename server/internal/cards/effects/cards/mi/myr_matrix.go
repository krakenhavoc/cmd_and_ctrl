package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myr Matrix — Artifact {5} (Darksteel, S82 OLD gap batch d065, #5605):
//
//	"Indestructible
//	 Myr creatures get +1/+1.
//	 {5}: Create a 1/1 colorless Myr artifact creature token."
//
// Pride of the Perfect's lord anthem, but over every Myr on the battlefield
// (YoursOnly unset), plus Myr Turbine's token body for the mana ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "46a07fdd-0ca3-4654-9caa-a88fae80c414",
		Name:            "Myr Matrix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible"},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Myr"}}, 1, 1),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}: Create a 1/1 colorless Myr artifact creature token.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{5}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 colorless Myr artifact"), N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
