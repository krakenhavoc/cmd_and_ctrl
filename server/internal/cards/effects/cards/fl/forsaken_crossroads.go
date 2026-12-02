package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Forsaken Crossroads — Land (Mystery Booster 2 playtest card, S82 gap batch
// d133, #5465):
//
//	"Forsaken Crossroads enters the battlefield tapped.
//	 As Forsaken Crossroads enters the battlefield, choose a color.
//	 When Forsaken Crossroads enters the battlefield, scry 1. If you weren't the
//	 starting player, you may untap Forsaken Crossroads instead.
//	 {T}: Add one mana of the chosen color."
//
// Edgewall Inn's tapped entry, colour prompt and chosen-colour mana, and a
// trigger (ForsakenCrossroadsEntry): the starting player (g.StartingSeat) scries
// 1; anyone else is asked whether to untap the land instead of scrying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c70598e1-30c6-4f92-a265-34a7a73bc2b8",
		Name:         "Forsaken Crossroads",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForMana, "Forsaken Crossroads"),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Forsaken Crossroads — scry 1; if you weren't the starting player, you may untap it instead", effects.ForsakenCrossroadsEntry),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			ProducedFunc: effects.ProducedChosenColor(),
			Label:        "Add one mana of the chosen color",
		}},
	})
}
