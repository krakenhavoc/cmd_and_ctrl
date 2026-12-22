package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Very Cryptic Command — Instant {1}{U}{U}{U} (Unstable, the 49e printing, S82
// gap7 f169, #6479, oracle a84f0b11-5c59-4bab-81ef-a84470fb2ade):
//
//	"Choose two —
//	 • Counter target black-bordered spell.
//	 • Return target creature to its owner's hand.
//	 • Untap each permanent you control with a watermark.
//	 • Roll two six-sided dice. Target player mills X cards, where X is the total
//	   of those results."
//
// Two different modes chosen as it is cast (CR 700.2). "Black-bordered" is the
// border of the spell card's printing (game.PrintedFacts.BorderColor, S7-10),
// so a copy of a spell, a spell with no printing and a silver- or white-bordered
// one are not legal targets; "with a watermark" is a permanent whose printing has
// one. The dice are rolled as the mode resolves and the target player mills the
// total, a library with fewer cards milling what it has (CR 701.17b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a84f0b11-5c59-4bab-81ef-a84470fb2ade",
		Name:         "Very Cryptic Command",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerCombatGrant},
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Counter target black-bordered spell.",
				effects.TargetSpell("target black-bordered spell", effects.F167Bordered("black")),
				effects.CounterTheModesTarget),
			effects.ModeWithPurpose(effects.ModeDoing("Return target creature to its owner's hand.",
				effects.TargetCreature("target creature"),
				effects.BounceTheModesTarget), game.Purpose{RemovesByBounce: true}), // #7088: a bounce, which indestructible does not stop
			effects.ModeDoing("Untap each permanent you control with a watermark.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.F169UntapEachPermanentYouControlWithAWatermark(ctx)
				}),
			effects.ModeDoing("Roll two six-sided dice. Target player mills X cards, where X is the total of those results.",
				effects.TargetPlayer("target player"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.RollDice{Sides: 6, N: 2, Then: veryCrypticMillTotal, TailCarry: []uuid.UUID{t.ID}}.Apply(ctx)
				}),
		),
	})
}

// veryCrypticMillTotal is the answer to the dice: the target player (the tail's
// carry) mills the total of the two results. An on-disk key: never renamed.
var veryCrypticMillTotal = effects.CardTail("dice/s82-old-f169-very-cryptic-command-mill", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	total := 0
	for _, r := range o.Rolls {
		total += r
	}
	return effects.MillCards{Player: o.Tail.Carry[0], N: total}.Apply(ctx)
})
