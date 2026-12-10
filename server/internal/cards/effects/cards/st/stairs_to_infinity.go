package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stairs to Infinity — Plane — Xerex (Planechase Anthology, S82 GAP8 seam
// S8-07, #6479):
//
//	"Players have no maximum hand size.
//	 Whenever you roll the planar die, draw a card.
//	 Whenever chaos ensues, reveal the top card of your planar deck. You may
//	 put it on the bottom of your planar deck."
//
// A plane (ADR 0216 §6). The hand-size static is Price of Knowledge's,
// working from the command zone (CR 901.7). "Whenever you roll the planar
// die" is any face of the planar controller's roll (Ten Wizards Mountain's
// shape). The chaos ability reveals the top planar card to every player and
// asks the planar controller whether it goes to the bottom; a "no" leaves it
// on top, revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a425df4-7010-462e-9cb5-20389bac721c",
		Name:         "Stairs to Infinity",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		HandSize:     []game.HandSizeStatic{effects.PlayersHaveNoMaxHandSize()},
		Triggered: []game.TriggeredAbility{
			effects.F003WheneverYouRollThePlanarDie("Stairs to Infinity — draw a card", effects.Do(effects.DrawCards{N: 1})),
			effects.WheneverChaosEnsues("Stairs to Infinity — reveal the top card of your planar deck; you may put it on the bottom",
				func(g *game.Game, item *game.StackItem) error {
					top := g.RevealTopPlanarCardsForEffect(item.Controller, 1)
					if len(top) == 0 {
						return nil
					}
					name := "the revealed card"
					if c, ok := g.PlanarDeckCardForEffect(top[0]); ok {
						name = c.Name
					}
					return effects.MayChoice{
						Question: "Stairs to Infinity — put " + name + " on the bottom of your planar deck?",
						Then:     stairsToInfinityBottom,
						Carry:    []uuid.UUID{top[0]},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// stairsToInfinityBottom is "you may put it on the bottom of your planar
// deck": on a yes, the revealed card (Carry[0]) goes to the bottom if it is
// still in the planar deck. An on-disk key: never renamed, never reused.
var stairsToInfinityBottom = effects.MayYes("stairs-to-infinity/bottom-revealed-planar-card", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	ctx.Game.PutPlanarCardsOnBottomForEffect(r.Carry[:1])
	return nil
})
