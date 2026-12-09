package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rites of Initiation — Instant {R} (Odyssey, S82 gap batch d020, #5613):
//
//	"Discard any number of cards at random. Creatures you control get +1/+0
//	 until end of turn for each card discarded this way."
//
// The number is the controller's choice, up to their hand (a number chosen, not
// cards: the cards are drawn at random, CR 701.9b); that many are discarded at
// random and the creatures get +N/+0.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77aa591d-efb5-48b5-98aa-5c8912ede11b",
		Name:         "Rites of Initiation",
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			hand := len(effects.AllHandCardIDs(ctx.Game, ctx.Controller()))
			if hand == 0 {
				return nil
			}
			return effects.ChooseNumber{
				Min:      0,
				Max:      hand,
				Question: "Rites of Initiation — how many cards will you discard at random?",
				Then:     ritesOfInitiationDiscard,
			}.Apply(ctx)
		},
	})
}

var ritesOfInitiationDiscard = effects.NumberThen("number/old-d020-rites-of-initiation", func(ctx *effects.Context, r game.NumberAnswer) error {
	n := r.Number
	if n <= 0 {
		return nil
	}
	if err := ctx.Game.DiscardRandomForEffect(ctx.Controller(), n); err != nil {
		return err
	}
	return effects.BoostUntilEOT{
		Match: effects.And(effects.Creature(), effects.YouControl()),
		Power: n,
		Label: "Rites of Initiation — +1/+0 for each card discarded",
	}.Apply(ctx)
})
