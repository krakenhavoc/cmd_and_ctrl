package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kindle the Carnage — Sorcery {1}{R}{R} (Dissension, S82 OLD gap d072, #5598):
//
//	"Discard a card at random. If you do, Kindle the Carnage deals damage equal
//	 to that card's mana value to each creature. You may repeat this process any
//	 number of times."
//
// A keyed loop in Ad Nauseam's shape: the random discard (CR 701.9b) is a keyed
// run whose tail reads the discarded card's mana value, deals that much to each
// creature as one damage event (OldB794DamageEachCreature), and then asks
// whether to repeat; a yes runs the pass again, a no ends it. An empty hand
// discards nothing, so nothing is dealt and nothing is asked: "if you do"
// fails, and there is no card to repeat with. The repeat answer is registered
// in init because the answer names the pass that names it.
//
// No simplification.
func init() {
	kindleRepeat = effects.MayYes("confirm/s82-old-d072-kindle-the-carnage-repeat", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return kindlePass(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "6562f141-7f57-4218-b873-f2fc0211e124",
		Name:         "Kindle the Carnage",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return kindlePass(ctx)
		},
	})
}

var kindleRepeat game.ConfirmThen

func kindlePass(ctx *effects.Context) error {
	return ctx.Game.DiscardRandomKeyedForEffect(ctx.Controller(), 1, ctx.ItemTail(kindleDiscarded))
}

// kindleDiscarded is the pass after the discard: damage equal to the discarded
// card's mana value to each creature, then the offer to repeat. An on-disk key:
// never renamed, never reused.
var kindleDiscarded = effects.CardTail("then/s82-old-d072-kindle-the-carnage-discarded", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	if n := c.ManaValue(); n > 0 {
		if err := effects.OldB794DamageEachCreature(ctx, func(game.Card) int { return n }); err != nil {
			return err
		}
	}
	return effects.MayChoice{
		Question: "Kindle the Carnage — repeat the process?",
		YesLabel: "Discard another card at random",
		NoLabel:  "Stop",
		Then:     kindleRepeat,
	}.Apply(ctx)
})
