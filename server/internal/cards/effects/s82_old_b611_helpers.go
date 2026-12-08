package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB611EachOpponentTakesThree is "[this] deals 3 damage to each opponent"
// (Sizzle): one damage instance to every opponent still in the game.
func OldB611EachOpponentTakesThree(item *game.StackItem, ctx *Context) error {
	return DamageToEachOpponent(ctx.Game, item, 3)
}

// oldB611ManaClashRounds bounds the repeat of Mana Clash. Each round ends the
// loop with probability 1/4, so the bound is never reached in play; it only
// keeps a coin rule that forced tails from hanging the table.
const oldB611ManaClashRounds = 10000

// OldB611ManaClash is Mana Clash's resolution: the caster and the target
// opponent each flip an uncalled coin (CR 705.1), 1 damage goes to each player
// whose coin is tails as one damage instance, and the round repeats until both
// coins are heads on the same flip. Heads is true. A target that is no longer
// a legal player ends the spell with nothing done (CR 608.2b).
func OldB611ManaClash(item *game.StackItem, ctx *Context) error {
	opp, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	return oldB611ManaClashRound(ctx, opp, 0)
}

// oldB611ManaClashRound flips the caster's coin of one round. S10-07: each
// coin can wait for a reflip, so a round is two keyed tails: the caster's
// face rides the second flip as the tail's N (round*2 + heads), the
// opponent in its Carry.
func oldB611ManaClashRound(ctx *Context, opp uuid.UUID, round int) error {
	if round >= oldB611ManaClashRounds {
		return nil
	}
	// The first tail is looked up by its key: the last tail starts the
	// next round, and a package-level reference would be a cycle.
	mine, ok := game.TailRefByKey(oldB611ManaClashMineKey)
	if !ok {
		return nil
	}
	return FlipCoins{Prefer: HeadsWanted(1), Then: mine, TailN: round * 2, TailCarry: []uuid.UUID{opp}}.Apply(ctx)
}

// oldB611ManaClashMineKey is oldB611ManaClashMine's on-disk key.
const oldB611ManaClashMineKey = "coin/mana-clash-mine"

// The tail under oldB611ManaClashMineKey has the opponent flip once the
// caster's coin landed. Registered here, read back by its key
// (oldB611ManaClashRound).
var _ = CoinFacesTail(oldB611ManaClashMineKey, func(ctx *Context, faces []bool, o game.TailOutcome) error {
	opp := CarriedID(o.Tail.Carry, 0)
	if len(faces) != 1 || opp == uuid.Nil {
		return nil
	}
	n := o.Tail.N
	if faces[0] {
		n++
	}
	return FlipCoins{Prefer: HeadsWanted(1), Then: oldB611ManaClashTheirs, TailN: n, TailCarry: []uuid.UUID{opp}, Player: opp}.Apply(ctx)
})

// oldB611ManaClashTheirs deals 1 damage to each player whose coin is tails,
// as one damage instance, and plays another round unless both are heads.
// An on-disk key.
var oldB611ManaClashTheirs = CoinFacesTail("coin/mana-clash-theirs", func(ctx *Context, faces []bool, o game.TailOutcome) error {
	opp := CarriedID(o.Tail.Carry, 0)
	if len(faces) != 1 || opp == uuid.Nil {
		return nil
	}
	mine, theirs, round := o.Tail.N%2 == 1, faces[0], o.Tail.N/2
	if mine && theirs {
		return nil
	}
	me, source := ctx.Controller(), ctx.Source()
	if err := ctx.Game.DamageInstanceForEffect(func() error {
		for i, heads := range []bool{mine, theirs} {
			if heads {
				continue
			}
			who := me
			if i == 1 {
				who = opp
			}
			if err := (DealDamage{Source: source, Target: who, Amount: 1}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return oldB611ManaClashRound(ctx, opp, round+1)
})
