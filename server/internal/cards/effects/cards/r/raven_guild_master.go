package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raven Guild Master — Creature — Human Wizard Mutant {1}{U}{U}, 1/1
// (Scourge, S82 gap batch d029, #5608):
//
//	"Whenever this creature deals combat damage to a player, that player
//	 exiles the top ten cards of their library.
//	 Morph {2}{U}{U}"
//
// The player damaged exiles the cards face up (a library of fewer exiles what
// it has, CR 701.17b's mill rule applied to exile).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "1dfaa773-7cd5-4489-9790-661cef4ed6f3",
		Name:             "Raven Guild Master",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Raven Guild Master — that player exiles the top ten cards of their library", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				_, err := g.MillToZoneForEffect(item.Trigger.Event.Target, 10, game.ZoneExile)
				return err
			}),
		},
	})
}
