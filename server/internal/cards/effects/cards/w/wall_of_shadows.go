package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wall of Shadows — Creature — Wall {1}{B}{B}, 0/1 (Legends, S82 seam
// target-clause-only-subtype, #5639):
//
//	"Defender
//	 Prevent all damage that would be dealt to this creature by creatures it's
//	 blocking.
//	 This creature can't be the target of spells that can target only Walls or
//	 of abilities that can target only Walls."
//
// The prevention is Wall of Vapor's (OldB875PreventDamageFromCreaturesItsBlocking).
// The bar reads the target CLAUSE, not the source: every catalog "target Wall"
// clause whose spell or ability can target nothing else declares it
// (OnlyTargets, game.TargetSpec.OnlySubtype), and CantBeTargetedByOnlySubtype
// refuses a clause that does, from a spell or from an ability, at announce (CR
// 601.2c) and again as it resolves (CR 608.2b). "Destroy target creature" still
// targets it, as does Glyph of Delusion, whose other clause can target a
// non-Wall.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0e6ff89e-9ae7-4dc3-98b7-05401c5df266",
		Name:            "Wall of Shadows",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Static: []game.StaticAbility{
			effects.CantBeTargetedByOnlySubtype("Wall", "Wall of Shadows can't be the target of spells or abilities that can target only Walls"),
		},
		Replacements: []game.ReplacementEffect{
			effects.OldB875PreventDamageFromCreaturesItsBlocking("Wall of Shadows — prevent all damage that would be dealt to it by creatures it's blocking"),
		},
	})
}
