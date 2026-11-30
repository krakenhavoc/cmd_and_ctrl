package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kobold Overlord — Creature — Kobold {1}{R}, 1/2 (Legends, S82 OLD batch 875, #5639):
//
//	"First strike
//	 Other Kobold creatures you control have first strike."
//
// Rhox Pikemaster's lord shape with the Kobold type: a layer-6 keyword grant to
// the other Kobolds its controller controls, read live through the layers.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5839bc83-868e-402a-9233-ad3d2871ac6d",
		Name:            "Kobold Overlord",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Kobold"}, Others: true, YoursOnly: true}, "first strike"),
		},
	})
}
