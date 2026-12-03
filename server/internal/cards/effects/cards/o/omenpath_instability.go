package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Omenpath Instability — Phenomenon (Unknown Event playtest, GAP7 seam
// S7-01, #6479):
//
//	"When you encounter this phenomenon, each player creates an Entropy
//	 enchantment token with "Sacrifice this enchantment: Chaos ensues.
//	 Activate only as a sorcery" and an Omenpath enchantment token with
//	 "Sacrifice this enchantment: Planeswalk. Activate only as a sorcery."
//	 (Then Planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). Each player, in turn order
// from the active player, creates one of each token
// (effects.EntropyToken, effects.OmenpathToken: colorless enchantments
// with no subtype, as the text names no colour). The Entropy makes chaos
// ensue (CR 311.7: every face-up plane's chaos ability triggers,
// controlled by the planar controller). The Omenpath planeswalks, which
// only the planar controller may do (CR 701.31a): for anyone else it is
// sacrificed for nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3b5f778-8857-498e-9b1c-f89cfb6f34b2",
		Name:         "Omenpath Instability",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Omenpath Instability — each player creates an Entropy token and an Omenpath token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, p := range effects.SeatsFromActive(g) {
						for _, tmpl := range []game.Card{effects.EntropyToken(), effects.OmenpathToken()} {
							if err := (effects.CreateToken{Controller: p, Template: tmpl, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
								return err
							}
						}
					}
					return nil
				}),
		},
	})
}
