package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Six-y Beast — Creature {3}{R} 0/0 (Unfinity Sticker Sheets / und,
// S8-21):
//
//	"As this creature enters, you secretly put six or fewer +1/+1
//	 counters on it, then an opponent guesses the number of counters. If
//	 that player guesses right, sacrifice this creature after it enters."
//
// As it enters (CR 614.12) its controller names the guessing opponent,
// then a secret choice round asks the
// controller for a number from 0 to 6 and the opponent for a guess from 0
// to 6, the guess made without seeing the number. Both are revealed
// together; the creature gets that many +1/+1 counters, and a right guess
// sacrifices it (only while its controller still controls it, CR
// 701.21a). The prompts are asked from the AsEnters hook, the as-enters
// family's declared window (effects/choose_number.go): the creature is
// on the battlefield with no counters while they are open, the prompts
// block the table and hold the resolution that put it there, so no
// state-based action sees it as a 0/0 and nothing can act in that window.
//
// A bot puts six counters on it and guesses three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b40202ff-8c51-4ca5-a641-61bc5c21ba79",
		Name:         "Six-y Beast",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			return effects.ChoosePlayer{
				Among:    effects.Opponents,
				Question: "Six-y Beast — choose an opponent to guess the number of counters",
				Decides:  true,
				ThenKey:  sixyBeastGuesser,
			}.Apply(effects.AsEntersStandIn(ctx.Game, card))
		},
	})
}

// sixyBeastGuesser starts the round once the guesser is named. An
// on-disk key.
var sixyBeastGuesser = effects.ChoosePlayerThen("option-pick/six-y-beast-guesser", func(ctx *effects.Context, opp uuid.UUID, _ []uuid.UUID) error {
	asks := []game.VoteAsk{
		effects.SecretNumberAsk(ctx.Controller(), "Six-y Beast — secretly choose how many +1/+1 counters it enters with (six or fewer)", 0, 6, 6),
	}
	var carry []uuid.UUID
	if opp != uuid.Nil {
		effects.NotePileOrGuess(ctx)
		guess := effects.SecretNumberAsk(opp, "Six-y Beast — guess the number of +1/+1 counters (a right guess sacrifices it)", 0, 6, 3)
		// S11-15: a guess about ask 0, shown to a guesser who chooses the
		// outcome (The Fact Checker).
		guess.GuessAbout = []int{0}
		asks = append(asks, guess)
		carry = []uuid.UUID{opp}
	}
	return effects.SecretChoices{
		Question: "Six-y Beast",
		Asks:     asks,
		Then:     sixyBeastRevealed,
		Carry:    carry,
	}.Apply(ctx)
})

// sixyBeastRevealed puts the counters and settles the guess. An on-disk
// key.
var sixyBeastRevealed = effects.VoteResultThen("secret/six-y-beast", func(ctx *effects.Context, r game.VoteResult) error {
	n, ok := effects.SecretNumberAnswer(r, 0)
	if !ok || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	if n > 0 {
		if err := ctx.Game.AddCounterByForEffect(ctx.Controller(), ctx.Source(), game.CounterPlusOne, n); err != nil {
			return err
		}
	}
	guess, guessed := effects.SecretNumberAnswer(r, 1)
	if !guessed || guess != n {
		return nil
	}
	src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok || src.Controller != ctx.Controller() {
		return nil
	}
	return effects.SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
})
