package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chittering Witch — Creature — Human Warlock {3}{B}, 2/2 (Tarkir: Dragonstorm Commander)
// Commander):
//
//	"When this creature enters, create a number of 1/1 black Rat
//	 creature tokens equal to the number of opponents you have.
//	 {1}{B}, Sacrifice a creature: Target creature gets -2/-2 until end
//	 of turn."
//
// The Rats are counted as the trigger resolves, over the opponents still
// in the game (the printed ruling). The ability is Plagued Rusalka's with
// the Witch able to sacrifice herself as the cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b1aa532-4f19-407e-83a5-13b3160ad8c2",
		Name:         "Chittering Witch",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Chittering Witch — create a number of 1/1 black Rat creature tokens equal to the number of opponents you have",
				effects.Do(effects.CreateTokensForEach{Template: effects.TokenCard("1/1 black Rat"), Name: "opponent you have",
					Read: game.FootprintCondOpponents, Count: effects.OpponentCount})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}, Sacrifice a creature: Target creature gets -2/-2 until end of turn.",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, -2, -2)), game.AnswerSacOutlet|game.AnswerRemove),
			Cost:    effects.Plus(effects.ManaCost("{1}{B}"), effects.SacrificeACreature()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Chittering Witch — -2/-2", -2, -2),
		}},
	})
}
