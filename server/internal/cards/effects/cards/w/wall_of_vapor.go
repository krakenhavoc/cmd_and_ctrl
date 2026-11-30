package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Vapor — Creature — Wall {3}{U}, 0/1 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender
//	 Prevent all damage that would be dealt to this creature by creatures it's
//	 blocking."
//
// A standing CR 615 prevention (OldB875PreventDamageFromCreaturesItsBlocking), judged as
// each damage event would happen: only a creature this Wall is blocking at that moment,
// whether the damage is combat damage or not.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7d08d128-863c-4cca-837f-847ff44acef5",
		Name:            "Wall of Vapor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Replacements: []game.ReplacementEffect{
			effects.OldB875PreventDamageFromCreaturesItsBlocking("Wall of Vapor — prevent all damage that would be dealt to it by creatures it's blocking"),
		},
	})
}
