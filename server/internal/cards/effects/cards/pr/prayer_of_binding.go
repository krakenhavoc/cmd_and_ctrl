package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Prayer of Binding — Enchantment {3}{W} (Foundations, #4465):
//
//	"Flash
//	 When this enchantment enters, exile up to one target nonland
//	 permanent an opponent controls until this enchantment leaves the
//	 battlefield. You gain 2 life."
//
// Makeshift Binding with Earth Kingdom Jailer's "up to one" over any
// nonland permanent. The exile is exileChosenTargetUntilThisLeaves: the
// permanent returns under its owner's control when the Prayer leaves, and
// nothing is exiled if the Prayer left before the trigger resolved. The
// 2 life follows either way, and with no target chosen it is all the
// trigger does. A chosen target that is gone by resolution leaves the
// trigger with no legal target, so it does nothing, the life included.
// Flash rides PrintedKeywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4505ff9f-97f1-45d1-aea9-5590fefb4a4d",
		Name:            "Prayer of Binding",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Answers: game.AnswerRemove},
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Prayer of Binding — exile up to one target nonland permanent an opponent controls until this enchantment leaves the battlefield; you gain 2 life",
				effects.ExileChosenTargetUntilThisLeavesThenGainLife(
					"Prayer of Binding — the exiled permanent returns when Prayer of Binding leaves the battlefield", 2)),
				effects.TargetPermanent("up to one target nonland permanent an opponent controls", effects.Nonland(), effects.OpponentControls()).WithCount(0, 1)), game.Purpose{ExilesUntilLeaves: true}),
		},
	})
}
