package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jhoira of the Ghitu — Legendary Creature — Human Wizard {1}{U}{R}, 2/2
// (Future Sight, S82, #5594):
//
//	"{2}, Exile a nonland card from your hand: Put four time counters on the
//	 exiled card. If it doesn't have suspend, it gains suspend."
//
// The exile is a cost, so the card is gone when the ability goes on the stack
// (CR 602.2b); the effect counts down the card the cost really exiled
// (Context.Exiled) with Kang Prime's seam (game.GainSuspendForEffect): the four
// counters first, then suspend only for a card that does not print it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad3f4ec9-9905-421b-98ed-78bb6fc9b450",
		Name:         "Jhoira of the Ghitu",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Exile a nonland card from your hand: Put four time counters on the exiled card. If it doesn't have suspend, it gains suspend.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost: effects.Plus(effects.ManaCost("{2}"), effects.ExileFromHand(1, "a nonland card from your hand",
				func(c game.Card) bool { return !c.IsLand() })),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, id := range ctx.Exiled() {
					if err := g.GainSuspendForEffect(item.Controller, id, 4); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
