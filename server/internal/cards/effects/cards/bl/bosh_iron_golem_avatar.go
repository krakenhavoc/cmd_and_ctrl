package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bosh, Iron Golem Avatar — Vanguard (MTGO Vanguard, hand +0, life -2):
//
//	"{X}, Sacrifice an artifact with mana value X: Bosh, Iron Golem Avatar
//	 deals X damage to any target."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). X is announced first and the artifact sacrificed must
// have mana value X (CR 601.2b, 602.2b), as Scrap Welder's does. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "311ed4d8-1713-4a77-a9a7-b9dad7c10b1f",
		Name:         "Bosh, Iron Golem Avatar",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, Sacrifice an artifact with mana value X: Bosh, Iron Golem Avatar deals X damage to any target.",
			Zones:   effects.VanguardZone,
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.NeoSacrificeAnArtifactWithManaValueX("an artifact you control with mana value X")),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if ctx.X() <= 0 {
					return nil
				}
				return effects.SourceDealsComputedDamageToEachLegalTarget(func(c *effects.Context) int { return c.X() })(g, item)
			},
		}},
	})
}
