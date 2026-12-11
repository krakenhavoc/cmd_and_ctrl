package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Twining Twins // Swift Spiral — Creature — Faerie Wizard {2}{U}{U}, 4/4
// // Instant — Adventure {1}{W} (Wilds of Eldraine, #4471):
//
//	Twining Twins — "Flying, vigilance, ward {1}"
//	Swift Spiral — "Exile target nontoken creature. Return it to the
//	 battlefield under its owner's control at the beginning of the next
//	 end step. (Then exile this card. You may cast the creature later from
//	 exile.)"
//
// Both faces register under the Adventure keyspace (the bare oracle ID
// and "#1"). Ward is the shared trigger. Swift Spiral is Eerie
// Interlude's exile and delayed return (CR 603.7) on one nontoken
// creature, anyone's: it comes back under its owner's control as a new
// object (CR 400.7). A target that left in response stays where it is
// (CR 608.2b). The Adventure lifecycle is the engine's (CR 715.3d).
//
// No simplification.
const TwiningTwinsOracleID = "105aea98-8eb9-4fb2-a0cb-7c7513317c5b"

func init() {
	effects.Register(effects.Spec{
		OracleID:        TwiningTwinsOracleID,
		Name:            "Twining Twins",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{1}"), "Twining Twins — ward {1}"),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     TwiningTwinsOracleID + "#1",
		Name:         "Swift Spiral",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target nontoken creature", effects.Not(effects.IsTokenPredicate())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileTargetsThenScheduleReturn(ctx, "Swift Spiral — return the exiled creature")
		},
	})
}
