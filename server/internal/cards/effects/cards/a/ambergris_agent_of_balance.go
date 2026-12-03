package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambergris, Agent of Balance — Legendary Creature — Dwarf Cleric {2}{R}{G},
// 4/3 (Alchemy: Baldur's Gate, S82 gap7 f084, #6479):
//
//	"Haste
//	 Whenever Ambergris, Agent of Balance attacks, you may discard your hand
//	 and draw two cards. When you do, put X +1/+1 counters on another target
//	 creature you control, where X is the number of cards you've discarded
//	 this turn."
//
// The "may" is the trigger's own prompt (CR 603.5). Doing it is discarding
// the whole hand and then drawing two; "when you do" is a reflexive trigger
// (CR 603.12) created once both are done, with its own target ("another" is
// object identity, CR 109.1). X is read as that trigger resolves, off the
// turn's discard tally for you, so cards discarded earlier this turn and
// the ones just discarded all count, and a target that has gone gets nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Ambergris, Agent of Balance — you may discard your hand and draw two cards"
	effects.Register(effects.Spec{
		OracleID:        "5e2a076b-3afd-432b-9246-c6a979c2b61d",
		Name:            "Ambergris, Agent of Balance",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventAttack, effects.ThisAttacked, label,
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						_, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
						return err
					}),
					effects.DrawCards{N: 2},
					effects.Instruction(func(ctx *effects.Context) error {
						return effects.WhenYouDo("Ambergris, Agent of Balance — put X +1/+1 counters on another target creature you control", ambergrisCountersBody).Apply(ctx)
					}),
				)),
				"Ambergris, Agent of Balance — discard your hand and draw two cards?"),
		},
	})
}

// ambergrisCountersBody is the reflexive trigger. An on-disk key: never
// renamed, never reused.
var ambergrisCountersBody = game.ReflexiveBody("ambergris-agent-of-balance/counters", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
		return nil
	}
	n := g.TurnTallyFor(item.Controller).CardsDiscarded
	if n <= 0 {
		return nil
	}
	return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: n}.Apply(ctx)
}), effects.ConstTargets(func() *game.TargetSpec {
	return effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl()))
}))
