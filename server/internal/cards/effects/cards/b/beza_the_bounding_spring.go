package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Beza, the Bounding Spring — Legendary Creature — Elemental Elk
// {2}{W}{W}, 4/5 (EDHREC rank 4110):
//
//	"When Beza enters, create a Treasure token if an opponent
//	 controls more lands than you. You gain 4 life if an opponent has
//	 more life than you. Create two 1/1 blue Fish creature tokens if
//	 an opponent controls more creatures than you. Draw a card if an
//	 opponent has more cards in hand than you."
//
// The catch-up card. Four mana for a 4/5 body is already playable;
// the four riders mean that in a four-player pod, where somebody is
// almost always ahead of you on each axis, Beza usually lands with
// two or three of them live. In a duel where you are winning she is
// a vanilla 4/5, which is the printed design and the reason she is
// a Commander card rather than a Standard one.
//
// FOUR INDEPENDENT "IF AN OPPONENT" CHECKS, EACH AGAINST ANY ONE
// OPPONENT. This is the half a reader gets wrong: it is not "the
// opponent who is ahead" and it is not "all opponents". Each clause
// asks whether SOME single opponent beats you on that one axis, and
// they can be four different players. Hence four separate reads
// rather than one comparison.
//
// STRICTLY MORE, NEVER TIED. "More lands than you" is a strict
// inequality, so an opponent with exactly as many lands gives
// nothing. That is the difference between a Beza that triggers off
// the table's average and one that triggers off a real deficit.
//
// PRINTED ORDER, EVALUATED AS EACH CLAUSE IS CARRIED OUT (CR 608.2).
// The order is observable: the Fish clause counts creatures BEFORE
// the two Fish exist, so Beza never fails her own creature check by
// having already made the tokens; and the draw clause counts your
// hand before the draw. Each clause is a step, so a Treasure that
// Esix, Fractal Bloom made a creature is counted by the Fish clause.
//
// An eliminated seat is not an opponent (CR 800.4a) and is skipped by
// every one of the four.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "020de6d7-f5a2-4036-ad25-451e5977b4d4",
		Name:         "Beza, the Bounding Spring",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Beza, the Bounding Spring — the four catch-up clauses", effects.Do(
				effects.Instruction(b39BezaLands), effects.Instruction(b39BezaLife), effects.Instruction(b39BezaCreatures), effects.Instruction(b39BezaHand))),
		},
	})
}

// b39BezaLands, b39BezaLife, b39BezaCreatures and b39BezaHand are the four
// printed clauses, each with its own independent "an opponent beats me" test.
func b39BezaLands(ctx *effects.Context) error {
	if !effects.B39AnOpponentControlsMoreLands(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
}

func b39BezaLife(ctx *effects.Context) error {
	if !effects.B39AnOpponentHasMoreLife(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.GainLife{Amount: 4}.Apply(ctx)
}

func b39BezaCreatures(ctx *effects.Context) error {
	if !effects.B39AnOpponentControlsMoreCreatures(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 blue Fish"), N: 2}.Apply(ctx)
}

func b39BezaHand(ctx *effects.Context) error {
	if !effects.B39AnOpponentHasMoreCardsInHand(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.DrawCards{N: 1}.Apply(ctx)
}
