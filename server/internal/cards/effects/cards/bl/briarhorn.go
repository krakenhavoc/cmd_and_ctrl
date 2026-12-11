package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Briarhorn — Creature — Elemental {3}{G} 3/3 (Lorwyn, #5593):
//
//	"Flash
//	 When this creature enters, target creature gets +3/+3 until end of turn.
//	 Evoke {1}{G} (You may cast this spell for its evoke cost. If you do, it's
//	 sacrificed when it enters.)"
//
// Offalsnout's flash and evoke with Rubblebelt Boar's trigger. Evoked, the
// enter trigger goes on the stack with the sacrifice trigger above it, so the
// pump resolves after Briarhorn has gone, and the target (which may be
// Briarhorn itself) is judged again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fcc7dd32-2198-446c-9144-e50d56ef53ed",
		Name:             "Briarhorn",
		Purpose:          game.Purpose{Answers: game.AnswerPump | game.AnswerMakesBlocker},
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flash"},
		AlternativeCosts: []game.AlternativeCost{effects.Evoke("{1}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Briarhorn — target creature gets +3/+3 until end of turn",
				effects.BoostTargetUntilEOT("Briarhorn — +3/+3", 3, 3)),
				effects.TargetCreature("target creature")),
		},
	})
}
