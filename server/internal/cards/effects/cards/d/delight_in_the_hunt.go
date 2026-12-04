package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Delight in the Hunt — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, create a 3/3 black Horror creature
//	 token and prevent all damage that would be dealt to creatures you control
//	 this turn."
//
// The Horror, then Inner Sanctum's shield (PreventDamageFromSource with no
// source named): every source, combat or not, over the creatures the
// archenemy controls as the damage would be dealt (CR 611.2c) until end of
// turn, so the new token is covered too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "33d3eb65-23a0-436d-96bb-37106a7a8e26",
		Name:         "Delight in the Hunt",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Delight in the Hunt — create a 3/3 black Horror; prevent all damage that would be dealt to creatures you control this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.F221HorrorToken(), N: 1}).Apply(ctx); err != nil {
						return err
					}
					return effects.PreventDamageFromSource{
						Protect: effects.ShieldCreaturesYouControl,
						Label:   "Delight in the Hunt — prevent all damage that would be dealt to creatures you control",
					}.Apply(ctx)
				}),
		},
	})
}
