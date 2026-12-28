package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Éowyn, Shieldmaiden — Legendary Creature — Human Knight {2}{U}{R}{W},
// 5/4 (EDHREC rank 4476):
//
//	"First strike
//	 At the beginning of combat on your turn, if another Human entered
//	 the battlefield under your control this turn, create two 2/2 red
//	 Human Knight creature tokens with trample and haste. Then if you
//	 control six or more Humans, draw a card."
//
// The Jeskai Human deck's payoff. Two hasty tramplers every combat is
// a clock on its own; the draw turns a wide Human board into a
// refill. The gate is the interesting part and it is the reason the
// card is built around cheap Humans rather than expensive ones: you
// have to have PLAYED one this turn.
//
// "If another Human entered … this turn" is an intervening-if clause
// (CR 603.4), so it is checked twice — once when the trigger would go
// on the stack, and again as it resolves. It reads the engine's
// per-turn subtype tally (EnteredWithSubtypeThisTurn), which counts
// permanents by the subtype they HAD as they entered, so a Human that
// entered and then died this turn still counts and a changeling
// counts. "ANOTHER" excludes Éowyn herself: when she is one of the
// Humans that entered this turn, the tally has to reach two.
//
// The "then if" is a second, separate check made as the trigger
// resolves, over the Humans on the battlefield at that moment (the
// Knight tokens are Humans, so they count towards the six they just
// helped make — which is printed, and is how the card actually
// draws).
//
// First strike rides PrintedKeywords; the tokens carry trample and
// haste, both canonical keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "98a2a642-a30a-43e7-b47f-4776c22d1cb0",
		Name:            "Éowyn, Shieldmaiden",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventStepBegan},
			AppliesTo: effects.AllOf(
				effects.StepBegan(game.StepBeginCombat, true),
				func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.B43AnotherHumanEnteredThisTurn(g, source)
				},
			),
			Key:    "Éowyn, Shieldmaiden — two 2/2 Human Knights, then draw on six Humans",
			Effect: effects.Do(effects.Instruction(eowynShieldmaidenKnights), effects.Instruction(eowynShieldmaidenDraws)),
		}},
	})
}

// eowynAnotherHumanEntered is the intervening if, re-checked as the ability
// resolves (CR 603.4): a false answer does nothing.
func eowynAnotherHumanEntered(ctx *effects.Context) bool {
	src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	return ok && effects.B43AnotherHumanEnteredThisTurn(ctx.Game, &src)
}

// eowynShieldmaidenKnights is the two Knights.
func eowynShieldmaidenKnights(ctx *effects.Context) error {
	if !eowynAnotherHumanEntered(ctx) {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("2/2 red Human Knight with trample and haste"), N: 2}.Apply(ctx)
}

// eowynShieldmaidenDraws is "Then if you control six or more Humans, draw a
// card", the new Knights counted.
func eowynShieldmaidenDraws(ctx *effects.Context) error {
	if !eowynAnotherHumanEntered(ctx) || effects.B43CreaturesOfSubtypeControlled(ctx.Game, ctx.Controller(), ctx.TextSubtype("Human")) < 6 {
		return nil
	}
	return effects.DrawCards{N: 1}.Apply(ctx)
}
