package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ember-Fist Zubera — Creature — Zubera Spirit {1}{R}, 1/2 (Champions of
// Kamigawa, S82 #5603):
//
//	"When this creature dies, it deals damage to any target equal to the
//	 number of Zubera that died this turn."
//
// The target is chosen as the trigger goes on the stack and the damage is the
// turn's Zubera deaths (ZuberaThatDiedThisTurn), this one included, dealt by
// the Zubera as it last existed (CR 608.2h) as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52a98d1c-602b-4893-870c-190317294181",
		Name:         "Ember-Fist Zubera",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Ember-Fist Zubera — damage to any target equal to the number of Zubera that died this turn",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.ZuberaThatDiedThisTurn(g, item)
					return effects.SourceDealsComputedDamageToEachLegalTarget(func(*effects.Context) int { return n })(g, item)
				}),
				effects.TargetAny()),
		},
	})
}
