package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orbweaver Kumo — Creature — Spirit {4}{G}{G}, 3/4 (Champions of Kamigawa, S82
// OLD gap batch d115, #5603):
//
//	"Reach
//	 Whenever you cast a Spirit or Arcane spell, this creature gains forestwalk
//	 until end of turn."
//
// Reach is printed. The trigger is Bounteous Kirin's cast condition (a Spirit or
// Arcane spell you cast, ChkB1SpiritOrArcane), with Matsu-Tribe Birdstalker's
// "gains <keyword> until end of turn" for the effect.
//
// No simplification.
func init() {
	const label = "Orbweaver Kumo — gains forestwalk until end of turn"
	effects.Register(effects.Spec{
		OracleID:        "a2b29ae0-feaf-4662-9aee-8c6179f91853",
		Name:            "Orbweaver Kumo",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, effects.ThisGainsKeywordUntilEndOfTurn("forestwalk", label)),
		},
	})
}
