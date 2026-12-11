package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dewdrop Spy — Creature — Faerie Rogue {1}{U}{U}, 2/2 (Morningtide, #5592):
//
//	"Flash
//	 Flying
//	 When this creature enters, look at the top card of target player's library."
//
// Rootwater Mystic's look (only the controller sees the card, it stays on
// top) on an enters trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "14bee98b-6dd8-48f3-8043-06f03cc93aa7",
		Name:            "Dewdrop Spy",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Dewdrop Spy — look at the top card of target player's library",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.LookAtLibraryThenPlace{
						Owner:     effects.TargetedPlayer(ctx),
						N:         1,
						Placement: game.LibraryPlaceTop,
						Label:     "Dewdrop Spy — look at the top card",
					}.Apply(ctx)
				}), effects.TargetPlayer("target player")),
		},
	})
}
