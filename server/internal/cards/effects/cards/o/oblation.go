package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oblation — Instant {2}{W} (Commander 2021, S82 older-set gap c006, #5504):
//
//	"The owner of target nonland permanent shuffles it into their library, then
//	 draws two cards."
//
// The shuffle-in is the ordinary tuck (a commander's owner is offered the
// command zone, CR 903.9), and the keyed tail runs once the permanent has gone:
// its owner shuffles, then draws two cards. A token still ceases to exist and
// its owner still shuffles and draws. A target that is no longer legal on
// resolution fizzles the whole spell (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "860e744d-899c-43c7-84bb-d52c69d2f45a",
		Name:         "Oblation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Draws: 2},
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(legal[0].ID)
			if !ok {
				return nil
			}
			return ctx.Game.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{legal[0].ID}, game.TuckOptions{},
				game.KeyedTail{Ref: oblationShuffleThenDraw, Player: c.Owner})
		},
	})
}

var oblationShuffleThenDraw = effects.CardTail("then/old-c006-oblation-shuffle-then-draw", func(ctx *effects.Context, o game.TailOutcome) error {
	if err := ctx.Game.ShuffleLibraryForEffect(o.Tail.Player); err != nil {
		return err
	}
	return effects.DrawCards{Player: o.Tail.Player, N: 2}.Apply(ctx)
})
