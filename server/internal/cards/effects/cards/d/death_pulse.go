package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Death Pulse — Instant {2}{B}{B} (Onslaught):
//
//	"Target creature gets -4/-4 until end of turn.
//	 Cycling {1}{B}{B}
//	 When you cycle this card, you may have target creature get -1/-1 until
//	 end of turn."
//
// Solar Blast's shape: the spell's own clause, the shared cycling ability,
// and a graveyard trigger on this card's EventCycle with its own optional
// target (CR 702.29d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2227bab2-36a0-47f1-a797-7b82323eca9d",
		Name:         "Death Pulse",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, -4, -4)), game.AnswerRemove),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.BoostTheTargetUntilEOT(-4, -4, "Death Pulse — -4/-4"),
		Activated:    []effects.ActivatedAbility{effects.Cycling("{1}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.Optional(
					effects.InGraveyard(effects.On(game.EventCycle, effects.Self, "Death Pulse — cycled: you may have target creature get -1/-1 until end of turn",
						effects.BoostTargetUntilEOT("Death Pulse — -1/-1", -1, -1))),
					"Death Pulse — have target creature get -1/-1 until end of turn?"),
				effects.TargetCreature("target creature")), effects.ForTargets(effects.HarmUntilEOT(0, -1, -1))),
		},
	})
}
