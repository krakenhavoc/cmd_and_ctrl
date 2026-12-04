package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deviant Skytech — Enchantment {2}{U} (Alchemy: Aetherdrift, S82 GAP7
// f093, #6479):
//
//	"Start your engines!
//	 When this enchantment enters, create two 1/1 colorless Thopter
//	 artifact creature tokens with flying.
//	 Max speed — Sacrifice this enchantment: Create two 1/1 colorless
//	 Thopter artifact creature tokens with flying."
//
// The sacrifice is a cost, so the tokens come even if the ability is
// responded to; the ability can be activated only while its controller has
// max speed (ADR 0138 §5).
//
// No simplification.
func init() {
	thopters := effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Thopter artifact with flying"), N: 2})
	effects.Register(effects.Spec{
		OracleID:        "c34ba73f-9c9a-4f54-b0ad-3e3c12a27ea6",
		Name:            "Deviant Skytech",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.StartYourEngines},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Deviant Skytech — create two 1/1 colorless Thopter artifact creature tokens with flying", thopters),
		},
		Activated: []effects.ActivatedAbility{effects.MaxSpeedActivated(effects.ActivatedAbility{
			Label:   "Max speed — Sacrifice this enchantment: Create two 1/1 colorless Thopter artifact creature tokens with flying.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.SacrificeThis(),
			Effect:  thopters,
		})},
	})
}
