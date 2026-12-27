package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rot Like the Scum You Are — Scheme (Duskmourn Commander, GAP7 batch f217,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create a 2/2 green Ooze creature
//	 token, then put a number of +1/+1 counters on it equal to the number of
//	 lands your opponents control."
//
// One keyed creation; its tail counts the lands the archenemy's opponents
// control as the counters are put on (the "then"), and puts them on the
// token that was made, if it is still on the battlefield.
//
// No simplification.
func init() {
	const name = "Rot Like the Scum You Are"
	effects.Register(effects.Spec{
		OracleID:     "8f47c236-46b6-47cb-9ea9-7adfef8fd8ce",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — create a 2/2 green Ooze, then put +1/+1 counters on it equal to the lands your opponents control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     item.SourceCardID,
						Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.TokenCard("2/2 green Ooze")), Count: 1}},
					}, ctx.ItemTail(rotLikeTheScumCounters))
				}),
		},
	})
}

// rotLikeTheScumCounters is the "then": +1/+1 counters on the Ooze equal to the
// number of lands the archenemy's opponents control, counted as the counters
// are put on (CR 608.2c). An on-disk key: never renamed, never reused.
var rotLikeTheScumCounters = effects.CardTail("tail/rot-like-the-scum-you-are-counters", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	n := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.IsLand() && ctx.Game.IsOpponent(ctx.Controller(), c.Controller) {
			n++
		}
	}
	return effects.AddCounter{Target: o.IDs[0], Kind: game.CounterPlusOne, N: n}.Apply(ctx)
})
