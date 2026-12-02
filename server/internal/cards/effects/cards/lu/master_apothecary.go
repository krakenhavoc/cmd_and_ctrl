package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Master Apothecary — Creature — Human Cleric {W}{W}{W}, 2/2 (Odyssey, S82 gap
// batch d016, #5613):
//
//	"Tap an untapped Cleric you control: Prevent the next 2 damage that would be
//	 dealt to any target this turn."
//
// Zombie Trailblazer's "tap an untapped <type> you control" cost with no
// "another", so the Apothecary may tap itself (it is a Cleric), and a Cleric
// that arrived this turn may pay it: the cost is not the {T} symbol (CR 302.6).
// Pearl Shard's one-use shield on the target until end of turn (CR 615.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "067b54e4-18f3-48e3-b824-3aba7fcf2408",
		Name:         "Master Apothecary",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped Cleric you control: Prevent the next 2 damage that would be dealt to any target this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapAnUntapped("an untapped Cleric you control", effects.OfCreatureType("Cleric")),
			Targets: effects.TargetAny(),
			Effect:  effects.PreventNextDamageToTheTarget("Master Apothecary", 2),
		}},
	})
}
