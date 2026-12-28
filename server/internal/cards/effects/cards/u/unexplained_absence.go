package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unexplained Absence — Instant {3}{W} (Murders at Karlov Manor Commander,
// #5368):
//
//	"For each player, exile up to one target nonland permanent that player
//	 controls. For each permanent exiled this way, its controller cloaks
//	 the top card of their library."
//
// One "up to one" clause per seat, counted from the caster (the table has
// at most four). The exile is one simultaneous move; the batch's
// last-known copies say who controlled each permanent, and each of them
// cloaks once per permanent they lost (CR 701.58a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71faaee5-70ff-449c-85c8-560eb189a0a7",
		Name:         "Unexplained Absence",
		Completeness: effects.CompletenessFull,
		// judged83: an exile, and each pick's controller cloaks a 2/2,
		// declared as that pick's return as Reality Shift's manifest is
		// (#6724, #7894).
		Purpose: effects.WithEmptyWithoutTargets(game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true,
			Targets: unexplainedAbsenceReturns()}),
		Targets: effects.Cmdr2S38SeatClauses(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.ExileCardsKeyedForEffect(ids, ctx.Tail(unexplainedAbsenceCloak))
		},
	})
}

// unexplainedAbsenceReturns is one face-down 2/2 return per seat clause.
func unexplainedAbsenceReturns() *game.TargetPurposes {
	var ts []game.TargetPurpose
	for k := 0; k < game.MaxTableSeats; k++ {
		ts = append(ts, effects.RemovalReturning(k, game.TargetReturn{FaceDown: 1}))
	}
	return game.ForTargets(ts...)
}

var unexplainedAbsenceCloak = effects.MassTail("mass/unexplained-absence-cloak", func(ctx *effects.Context, swept []game.Card, _ int) error {
	for _, c := range swept {
		if _, err := (effects.CloakTopOfLibrary{Player: c.Controller}).Do(ctx); err != nil {
			return err
		}
	}
	return nil
})
