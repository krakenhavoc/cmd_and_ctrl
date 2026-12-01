package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Embodiment of Insight — Creature — Elemental {4}{G}, 4/4 (Oath of the
// Gatewatch, S82 gap batch c011, #5545):
//
//	"Vigilance
//	 Land creatures you control have vigilance.
//	 Landfall — Whenever a land you control enters, you may have target land
//	 you control become a 3/3 Elemental creature with haste until end of
//	 turn. It's still a land."
//
// Embodiment of Fury's card with vigilance for trample: the grant is a layer 6
// keyword over the land creatures you control, read live; the landfall target
// is chosen as the trigger goes on the stack and the "may" asked as it
// resolves; the animation is the shared EmbodimentAnimateLand. The entering
// land may be its own target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ee1c7532-dc97-432d-964f-1c4087ab5248",
		Name:            "Embodiment of Insight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static:          []game.StaticAbility{effects.KeywordGrant(effects.B31LandCreaturesYouControl, "vigilance")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.Landfall("Embodiment of Insight — you may have target land you control become a 3/3 Elemental creature with haste until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						return effects.EmbodimentAnimateLand(g, item, "Embodiment of Insight")
					}),
				effects.TargetPermanent("target land you control", effects.Land(), effects.YouControl())),
				"Embodiment of Insight — have target land you control become a 3/3 Elemental creature with haste until end of turn?"),
		},
	})
}
