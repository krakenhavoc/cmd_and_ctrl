package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Break Under Pressure — Instant {2}{B}:
//
//	"Target opponent sacrifices a creature or planeswalker with the
//	 greatest mana value among creatures and planeswalkers they control.
//	 You gain 2 life."
//
// Soul Shatter's edict aimed at one opponent: the sacrifice is THEIR
// choice among the tied greatest (so hexproof is irrelevant to the
// permanent), and the targeted opponent is the only one asked. The
// life is gained whether or not they had anything to sacrifice.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8dd23c50-cc84-4064-89cd-8d52fbfbd4ab",
		Name:         "Break Under Pressure",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		// The life waits for the sacrifice the opponent is asked about (CR 608.2c, #4155).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				if t, ok := effects.FirstLegalTarget(ctx); ok && t.Kind == game.TargetPlayer {
					ctx.Game.PlayerSacrificesForEffect(ctx.Source(), t.ID,
						effects.SacrificeSpec("a creature or planeswalker with the greatest mana value",
							effects.B10GreatestManaValueCreatureOrPlaneswalkerYouControl()),
						"Break Under Pressure — sacrifice a creature or planeswalker with the greatest mana value")
				}
				return nil
			}),
			effects.GainLife{Amount: 2},
		),
	})
}
