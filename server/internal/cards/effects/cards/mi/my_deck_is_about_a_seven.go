package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Deck is About a Seven — Instant {3}{R} (Unknown Event playtest, gap7 f064,
// #6479):
//
//	"Choose a number between 6 and 8. My Deck is About a Seven deals that much
//	 damage to target creature."
//
// The creature is the spell's target, announced as it is cast; the number is chosen
// as the spell resolves, from 6 to 8 inclusive (Master of the Wild Hunt's number
// prompt), and handed to the damage with the target on the carry. The damage is the
// spell's own, and a target that has stopped being legal by resolution makes the
// whole spell fizzle before the number is ever asked (CR 608.2b).
//
// No simplification.
var myDeckIsAboutASevenDamage game.NumberThen

func init() {
	myDeckIsAboutASevenDamage = effects.NumberThen("number/my-deck-is-about-a-seven-damage", func(ctx *effects.Context, r game.NumberAnswer) error {
		if len(r.Carry) < 1 || r.Number <= 0 {
			return nil
		}
		return effects.DealDamage{Source: ctx.Source(), Target: r.Carry[0], Amount: r.Number}.Apply(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "6d623588-a7b8-4df1-a37f-fe959c4f0e93",
		Name:         "My Deck is About a Seven",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			return effects.ChooseNumber{
				Min: 6, Max: 8,
				Question: "My Deck is About a Seven — choose a number between 6 and 8 (that much damage to the creature)",
				Unit:     game.PayAmountDamage,
				Then:     myDeckIsAboutASevenDamage,
				Carry:    []uuid.UUID{t.ID},
			}.Apply(ctx)
		},
	})
}
