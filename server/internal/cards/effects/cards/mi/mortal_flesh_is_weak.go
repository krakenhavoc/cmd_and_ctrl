package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mortal Flesh Is Weak — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent's life total becomes the
//	 lowest life total among your opponents."
//
// The lowest total among the archenemy's living opponents is read first, then
// each opponent's life is set to it by gaining or losing the difference (CR
// 119.5), so "can't gain life" leaves a player where they were. The opponent
// who already has the lowest total is unchanged.
//
// No simplification.
func init() {
	const name = "Mortal Flesh Is Weak"
	effects.Register(effects.Spec{
		OracleID:     "5bc91576-572c-4131-a013-70bc1eb6ab23",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent's life total becomes the lowest life total among your opponents",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					first, lowest := true, 0
					var opponents []*game.Player
					for _, seat := range effects.ApnapLivingSeats(g) {
						if p := g.PlayerByIDForEffect(seat); g.IsOpponent(item.Controller, seat) && p != nil {
							opponents = append(opponents, p)
							if first || p.Life < lowest {
								lowest, first = p.Life, false
							}
						}
					}
					for _, p := range opponents {
						if err := effects.B31LifeBecomes(ctx, p.ID, lowest); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
