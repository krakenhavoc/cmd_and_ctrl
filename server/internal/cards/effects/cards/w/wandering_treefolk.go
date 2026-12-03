package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wandering Treefolk — Creature — Treefolk {1}{G}, 2/3 (Alchemy: Dominaria
// United, S82 GAP7 batch f107, #6479):
//
//	"Vigilance
//	 Domain — {7}{G}: Seek a creature card. This ability costs {1} less to
//	 activate for each basic land type among lands you control."
//
// The discount is the domain cost reduction (DomainCostReduction), on generic
// mana only (CR 601.2f), read as the ability is activated. The seek (seek.go,
// seam S7-03) puts one random creature card into the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f515cdc8-c39f-4c98-a970-faafad458ec2",
		Name:            "Wandering Treefolk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Domain — {7}{G}: Seek a creature card. This ability costs {1} less to activate for each basic land type among lands you control.",
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{7}{G}"),
			CostModifiers: []game.CostModifier{
				effects.DomainCostReduction("This ability costs {1} less to activate for each basic land type among lands you control."),
			},
			Effect: effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsCreature() }}),
		}},
	})
}
