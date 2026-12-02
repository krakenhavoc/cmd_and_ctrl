package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fire Juggler — Creature — Goblin Shaman {2}{R}, 2/2 (Morningtide, #5592):
//
//	"Whenever this creature becomes blocked, clash with an opponent. If you
//	 win, this creature deals 4 damage to each creature blocking it. (Each
//	 clashing player reveals the top card of their library, then puts that
//	 card on their choice of the top or bottom. A player wins if their card
//	 had a greater mana value.)"
//
// Battle-Scarred Goblin's becomes-blocked trigger (once per blocked attacker,
// CR 509.3c) with Ringskipper's clash: the damage is the clash's tail and reads
// the blockers as it runs, so a blocker removed meanwhile is not dealt any, and
// is the Juggler's, dealt as one instruction to every blocker.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd1b4235-f053-4c46-8993-ae8d7860a0f3",
		Name:         "Fire Juggler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, effects.Self,
				"Fire Juggler — clash with an opponent; if you win, it deals 4 damage to each creature blocking it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ClashWithAnOpponent{Then: ctx.ItemTail(fireJugglerClashed)}.Apply(ctx)
				}),
		},
	})
}

// fireJugglerClashed is "If you win, this creature deals 4 damage to each
// creature blocking it". An on-disk key.
var fireJugglerClashed = effects.CardTail("then/fire-juggler-clashed", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.WonTheClash(o) {
		return nil
	}
	blockers := effects.BlockersOf(ctx.Game, ctx.Source())
	if len(blockers) == 0 {
		return nil
	}
	return ctx.Game.DealDamageEachKeyedForEffect(ctx.Source(), blockers, 4, game.KeyedTail{})
})
