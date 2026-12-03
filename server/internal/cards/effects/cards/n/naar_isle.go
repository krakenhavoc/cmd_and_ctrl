package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Naar Isle — Plane — Wildfire (Planechase Anthology, S82 gap7, #6479):
//
//	"At the beginning of your upkeep, put a flame counter on Naar Isle, then Naar
//	 Isle deals damage to you equal to the number of flame counters on it.
//	 Whenever chaos ensues, Naar Isle deals 3 damage to target player or
//	 planeswalker."
//
// A plane (ADR 0216 §6). The counters are on the face-up plane itself
// (Pompeii's shape); the damage is dealt by the plane to the planar controller,
// who is the active player (CR 901.6). The chaos ability (CR 311.7) deals 3 to a
// player or planeswalker, judged again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3e0bcf65-1eaf-440f-a59b-0b11e1106135",
		Name:         "Naar Isle",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Naar Isle — put a flame counter on it, then it deals damage to you equal to its flame counters",
				func(g *game.Game, item *game.StackItem) error {
					n, ok := g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, "flame", 1)
					if !ok {
						return nil
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: n}.Apply(effects.NewContext(g, item))
				}),
			effects.Targeting(effects.WheneverChaosEnsues("Naar Isle — 3 damage to target player or planeswalker", effects.DamageToFirstTarget(3)),
				effects.TargetPlayerOrPlaneswalker()),
		},
	})
}
