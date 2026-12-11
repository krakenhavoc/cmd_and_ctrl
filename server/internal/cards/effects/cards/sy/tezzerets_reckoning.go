package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tezzeret's Reckoning — Instant {1}{U} (Alchemy: Phyrexia, S82 GAP7 f099,
// #6479):
//
//	"Exile three random cards from your library face down and look at them.
//	 For as long as they remain exiled, you may play one of those cards."
//
// Three cards are drawn at random from the whole library (the keyed pick
// stream, so a restore replays it; fewer when the library is smaller) and
// exiled face down, each readable by you alone. One play permission (a land
// included, with the turn's land drop) covers all of them for as long as each
// remains exiled and shares ONE use (BudgetGroup, CastsLeft 1): playing any of
// the three spends it for all.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f0f32c0-6869-4319-a871-d1f5894d8cc9",
		Name:         "Tezzeret's Reckoning",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			p := ctx.Game.PlayerByIDForEffect(item.Controller)
			if p == nil {
				return nil
			}
			ids := make([]uuid.UUID, 0, len(p.Library.Cards))
			for _, c := range p.Library.Cards {
				ids = append(ids, c.InstanceID)
			}
			pick := effects.RandomPick(ctx, ids, 3)
			if len(pick) == 0 {
				return nil
			}
			perm := game.CastPermission{
				BudgetGroup: uuid.New(),
				CastsLeft:   1,
				Duration:    game.WhileInZoneDuration(),
				Source:      item.SourceCardID,
				SourceName:  "Tezzeret's Reckoning",
				Label:       "Tezzeret's Reckoning — play one of the exiled cards",
			}
			return ctx.Game.ExileCardsFaceDownWithPermissionForEffect(pick, item.Controller, perm)
		},
	})
}
