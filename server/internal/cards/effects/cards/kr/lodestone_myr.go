package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lodestone Myr — Artifact Creature — Myr {4} 2/2 (Mirrodin, #5606):
//
//	"Trample
//	 Tap an untapped artifact you control: This creature gets +1/+1 until end
//	 of turn."
//
// Bramblesnap's ability over artifacts. Lodestone Myr is an artifact, so it
// may tap itself to pay; the cost is not the {T} symbol (CR 302.6), so a
// permanent that arrived this turn pays it, and the ability can be activated
// again for each untapped artifact.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7635fb35-7ac8-4e61-8a52-6b0c14cd88b8",
		Name:            "Lodestone Myr",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped artifact you control: This creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
			Cost:    effects.TapAnUntapped("an untapped artifact you control", effects.Artifact()),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Lodestone Myr — +1/+1 until end of turn"),
		}},
	})
}
