package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zimone's Homework — Enchantment {G}{U} (Unknown Event, S82 gap7 f081, #6479):
//
//	"At the beginning of your end step, if your life total is on the lazy
//	 caterer's sequence, create a Food token. If it's a Fibonacci number,
//	 create a 0/0 green and blue Fractal creature token, then put a +1/+1
//	 counter on each Fractal you control. If it's a square number, put
//	 three +1/+1 counters on each creature you control whose power and
//	 toughness are equal. (You'll want to look these up.)"
//
// The first "if" follows the trigger condition, so it is an intervening
// "if" (CR 603.4): the ability triggers only while your life total is a term
// of the lazy caterer's sequence (1, 2, 4, 7, 11, 16, 22, ...) and does
// nothing if it has stopped being one as it resolves. The other two
// sentences are ordinary resolution-time "if"s over the same life total,
// read when each is reached, so a total on several sequences does all that
// apply, in printed order. The Fractal exists before the counters are put,
// so it gets one; the creatures with equal power and toughness are read after
// the earlier sentences, so a Fractal that just grew counts when it is level.
//
// No simplification.
func init() {
	lazy := func(g *game.Game, you uuid.UUID) bool {
		return effects.OnLazyCaterersSequence(effects.F081LifeTotal(g, you))
	}
	effects.Register(effects.Spec{
		OracleID:     "6998608e-a9bd-48a5-bca3-665dbb0acd7e",
		Name:         "Zimone's Homework",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("your life total is on the lazy caterer's sequence",
				effects.PlayerReads{effects.LifeAny(game.FootprintYou)}, lazy,
				effects.AtYourEndStep("Zimone's Homework — end step", effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						return effects.CreateToken{Controller: ctx.Controller(), Template: effects.FoodToken(), N: 1}.Apply(ctx)
					}),
					effects.If{Cond: effects.CondPlayers{Name: "your life total is a Fibonacci number", Reads: effects.PlayerReads{effects.LifeAny(game.FootprintYou)}, Test: func(ctx *effects.Context) bool {
						return effects.IsFibonacciNumber(effects.F081LifeTotal(ctx.Game, ctx.Controller()))
					}}, Then: []effects.Applier{
						effects.Instruction(func(ctx *effects.Context) error {
							_, err := ctx.Game.CreateTokensForEffect(ctx.Controller(), ctx.TextToken(effects.TokenCard("0/0 green and blue Fractal")), 1, game.TokenEntryOptions{})
							return err
						}),
						effects.Instruction(func(ctx *effects.Context) error {
							return effects.PutCountersOnEachCreatureYouControlWhere(ctx, "+1/+1", 1, func(c game.Card) bool { return c.HasSubtypeWord("Fractal") })
						}),
					}},
					effects.If{Cond: effects.CondPlayers{Name: "your life total is a square number", Reads: effects.PlayerReads{effects.LifeAny(game.FootprintYou)}, Test: func(ctx *effects.Context) bool {
						return effects.IsSquareNumber(effects.F081LifeTotal(ctx.Game, ctx.Controller()))
					}}, Then: []effects.Applier{
						effects.Instruction(func(ctx *effects.Context) error {
							return effects.PutCountersOnEachCreatureYouControlWhere(ctx, "+1/+1", 3, func(c game.Card) bool {
								return c.CurrentPower() == c.CurrentToughness()
							})
						}),
					}},
				))),
		},
	})
}
