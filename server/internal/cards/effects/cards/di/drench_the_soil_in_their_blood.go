package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drench the Soil in Their Blood — Scheme (DCI promo, GAP7 batch f214,
// seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, after this main phase, there is
//	 an additional combat phase followed by an additional main phase.
//	 Creatures you control gain vigilance until end of turn."
//
// The archenemy sets it in motion as their precombat main phase begins
// (CR 904.9), so "this main phase" is that one: Relentless Assault's
// phases (ExtraCombatAndMainAfterThisMain), then vigilance for the
// creatures the archenemy controls as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5dfa845f-ca71-4f82-ab30-bc78f8061192",
		Name:         "Drench the Soil in Their Blood",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Drench the Soil in Their Blood — an additional combat phase and main phase; creatures you control gain vigilance",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := effects.ExtraCombatAndMainAfterThisMain().Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Creature(), effects.YouControl()),
						Keywords: []string{"vigilance"},
						Label:    "Drench the Soil in Their Blood — vigilance until end of turn",
					}.Apply(ctx)
				}),
		},
	})
}
