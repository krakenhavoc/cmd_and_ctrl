package cardsco

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crovax, Ascendant Hero — Legendary Creature — Human Noble {4}{W}{W}, 4/4
// (Planar Chaos, #5595, S82 gap batch d081):
//
//	"Other white creatures get +1/+1.
//	 Nonwhite creatures get -1/-1.
//	 Pay 2 life: Return Crovax to its owner's hand."
//
// Both anthems are layer 7c over every creature on the battlefield, whoever
// controls it, and the white test reads the colour a creature has now (layer 5
// has already applied, CR 613.1e), as Celestial Crusader's does. The first
// leaves Crovax out; the second cannot touch him, since he is white. The
// return is Cavern Harpy's life-payment bounce.
//
// No simplification.
func init() {
	nonwhite := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && !slices.Contains(target.EffectiveColors(), source.TextColor("W"))
	}
	minus := effects.B16Anthem(nonwhite, -1, -1)
	minus.Label = "Nonwhite creatures get -1/-1."
	plus := effects.B16Anthem(effects.TspB2OtherWhiteCreatures, 1, 1)
	plus.Label = "Other white creatures get +1/+1."
	effects.Register(effects.Spec{
		OracleID:     "0cbf6ad8-9bf1-455d-bd74-9c142e17acb0",
		Name:         "Crovax, Ascendant Hero",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{plus, minus},
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay 2 life: Return Crovax to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.PayLife(2),
			Effect:  effects.ReturnThisPermanentToOwnersHand,
		}},
	})
}
