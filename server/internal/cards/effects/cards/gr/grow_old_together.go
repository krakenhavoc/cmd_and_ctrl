package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grow Old Together — Instant {1}{G}{U} (Alchemy: Wilds of Eldraine, S82
// GAP7 f132, #6479):
//
//	"Seek two creature cards from among the top ten cards of your library,
//	 then shuffle. Creature cards in your hand perpetually get +1/+1."
//
// Seek (S7-03) over the top ten cards only: two different creature cards
// at random from the keyed pick stream (fewer when fewer are there) go to
// the hand, the library is shuffled, and then every creature card in the
// hand, the sought ones included, perpetually gets +1/+1 (S7-04). The seek
// is a tutor, declared in the purpose.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b02ce2b7-9765-419d-a863-e5ea41576174",
		Name:         "Grow Old Together",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			you := ctx.Controller()
			p := ctx.Game.PlayerByIDForEffect(you)
			if p == nil || p.Library == nil {
				return nil
			}
			var ids []uuid.UUID
			top := p.Library.Cards
			if len(top) > 10 {
				top = top[len(top)-10:]
			}
			for i := len(top) - 1; i >= 0; i-- {
				if top[i].IsCreature() {
					ids = append(ids, top[i].InstanceID)
				}
			}
			if len(ids) > 0 {
				if picked := ctx.Game.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 2); len(picked) > 0 {
					effects.NoteSeekCards(ctx, you, picked)
					if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(you, picked, game.KeyedTail{}); err != nil {
						return err
					}
				}
			}
			if err := ctx.Game.ShuffleLibraryForEffect(you); err != nil {
				return err
			}
			var hand []uuid.UUID
			if p.Hand != nil {
				for _, c := range p.Hand.Cards {
					if c.IsCreature() {
						hand = append(hand, c.InstanceID)
					}
				}
			}
			for _, id := range hand {
				if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
