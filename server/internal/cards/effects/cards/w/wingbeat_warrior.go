package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wingbeat Warrior — Creature — Bird Soldier Warrior {2}{W}, 2/1 (Legions, #5609):
//
//	"Flying
//	 Morph {2}{W}
//	 When this creature is turned face up, target creature gains first strike
//	 until end of turn."
//
// Flying is a printed keyword; the morph trigger (CR 708.8) is Aphetto
// Exterminator's with a first strike grant on its target. Face down it has no
// text (CR 708.2a). A target gone by resolution is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "857392fe-1ce6-4d53-b039-98339d292ebb",
		Name:             "Wingbeat Warrior",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Wingbeat Warrior — target creature gains first strike until end of turn",
					effects.VowB09GrantUntilEOTOnTarget("Wingbeat Warrior — first strike until end of turn", "first strike")),
				effects.TargetCreature("target creature")),
				effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "first strike"))),
		},
	})
}
