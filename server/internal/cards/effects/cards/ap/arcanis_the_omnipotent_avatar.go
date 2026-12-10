package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arcanis, the Omnipotent Avatar — Vanguard (MTGO Vanguard, hand +1, life -3):
//
//	"{X}, Return a creature you control with mana value X to its owner's
//	 hand: Draw a number of cards chosen at random between 0 and X. X can't
//	 be 0."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). X is announced first and the creature returned as a
// cost must have mana value X (ReturnToHandCost.Filter.ManaValueEqualsX,
// checked against the announced X like a sacrifice's). The number drawn is
// an integer 0 through X inclusive from the keyed pick stream, so a restore
// replays it. No simplification.
func init() {
	filter := effects.TargetPermanent("a creature you control with mana value X", effects.Creature(), effects.YouControl())
	filter.ManaValueEqualsX = true
	effects.Register(effects.Spec{
		OracleID:     "bdbe0932-3152-414d-b378-a10e766788d1",
		Name:         "Arcanis, the Omnipotent Avatar",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, Return a creature you control with mana value X to its owner's hand: Draw a number of cards chosen at random between 0 and X. X can't be 0.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerSacOutlet},
			Cost: effects.Plus(effects.ManaCost("{X}"), effects.MinX(1), game.AbilityCost{ReturnToHand: &game.ReturnToHandCost{
				Count:  1,
				Filter: filter,
				Label:  "a creature you control with mana value X",
			}}),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				if x <= 0 {
					return nil
				}
				n := g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), x+1)
				if n <= 0 {
					return nil
				}
				return effects.DrawCards{Player: item.Controller, N: n}.Apply(ctx)
			},
		}},
	})
}
