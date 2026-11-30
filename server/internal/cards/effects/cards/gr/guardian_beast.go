package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guardian Beast — Creature — Beast {3}{B}, 2/4 (Arabian Nights, S82 OLD batch
// 892, #5641):
//
//	"As long as this creature is untapped, noncreature artifacts you control
//	 can't be enchanted, they have indestructible, and other players can't gain
//	 control of them. This effect doesn't remove Auras already attached to those
//	 artifacts."
//
// Two statics over one set, "noncreature artifacts you control" while the Beast
// is untapped: the can't-be-enchanted and can't-gain-control bits
// (CantBecomeEnchantedAndOthersCantGainControl, #6203, which leaves Auras already
// attached) and the indestructible grant (Darksteel Forge's). The set is read
// through the layers, so an artifact that is also a creature is not covered.
//
// No simplification.
func init() {
	covered := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return source != nil && !source.Tapped && target.IsArtifact() && !target.IsCreature() &&
			target.Controller == source.Controller
	}
	effects.Register(effects.Spec{
		OracleID:     "34c3aebe-a224-426a-ae06-f3145193313e",
		Name:         "Guardian Beast",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CantBecomeEnchantedAndOthersCantGainControl(covered,
				"As long as this creature is untapped, noncreature artifacts you control can't be enchanted and other players can't gain control of them."),
			{
				Label:     "As long as this creature is untapped, noncreature artifacts you control have indestructible.",
				Layer:     game.Layer6Ability,
				AppliesTo: covered,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !effects.KeywordSliceContains(c.Abilities, "indestructible") {
						c.Abilities = append(c.Abilities, "indestructible")
					}
				},
			},
		},
	})
}
