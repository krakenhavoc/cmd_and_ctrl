package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Unseen — Creature — Human Wizard {1}{U}, 1/1 (Ice Age, S82,
// #5636):
//
//	"{1}{U}, {T}: Untap target artifact an opponent controls and gain control
//	 of it until end of turn. It gains haste until end of turn. When you lose
//	 control of the artifact, tap it."
//
// Ray of Command's steal on an artifact (StdB31Threaten: control until end of
// turn, untap, haste), then the delayed "when you lose control of the
// artifact, tap it" (WhenYouLoseControlOfThatTapIt, CR 603.7): it lasts until
// it triggers (CR 603.7b), normally when the theft ends in the cleanup step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d8857977-c8a5-4703-9aaa-331b17c7a713",
		Name:         "Magus of the Unseen",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}, {T}: Untap target artifact an opponent controls and gain control of it until end of turn. It gains haste until end of turn. When you lose control of the artifact, tap it.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target artifact an opponent controls", effects.Artifact(), effects.OpponentControls()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok {
					return nil
				}
				if err := effects.StdB31Threaten(ctx, t, "Magus of the Unseen"); err != nil {
					return err
				}
				return effects.WhenYouLoseControlOfThatTapIt(ctx, t.ID, "Magus of the Unseen — tap the artifact")
			},
		}},
	})
}
