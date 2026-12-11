package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seht's Tiger — Creature — Cat {2}{W}{W}, 3/3 (Commander 2017, S82 gap batch
// c009, #5533):
//
//	"Flash
//	 When this creature enters, you gain protection from the color of your
//	 choice until end of turn."
//
// The colour is chosen as the trigger resolves; the player gains protection
// (CR 702.16j: can't be targeted, dealt damage or enchanted by that colour).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7d71a78d-fda8-424d-b343-b901a0df3acf",
		Name:            "Seht's Tiger",
		Purpose:         game.Purpose{Answers: game.AnswerProtect | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Seht's Tiger — you gain protection from the color of your choice until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					effects.ChoosePlayerProtectionColor(effects.NewContext(g, item), "Seht's Tiger")
					return nil
				}),
		},
	})
}
