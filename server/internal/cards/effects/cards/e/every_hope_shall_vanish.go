package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Every Hope Shall Vanish — Scheme (Archenemy: Nicol Bolas, GAP7 batch f219,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent reveals their hand.
//	 Choose a nonland card from each of those hands. Those players discard
//	 those cards."
//
// Thoughtseize's reveal-and-choose, once for each opponent in APNAP order: every
// hand is revealed to the table as the ability resolves, then the archenemy
// chooses a nonland card from each hand in turn and that player discards it (CR
// 701.9a). A hand with no nonland card is revealed and nothing is chosen from it.
//
// No simplification.
func init() {
	const name = "Every Hope Shall Vanish"
	effects.Register(effects.Spec{
		OracleID:     "f24b52b8-b5e0-40b6-a058-91bb42f80f16",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent reveals their hand; choose a nonland card from each; those players discard those cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, seat := range effects.ApnapLivingSeats(g) {
						if !g.IsOpponent(item.Controller, seat) {
							continue
						}
						if err := (effects.ChooseFromRevealedHand{Player: seat, Filter: effects.Nonland(), Label: "nonland card"}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
