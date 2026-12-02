package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Retraced Image — Sorcery {U} (Torment, #5612):
//
//	"Reveal a card in your hand, then put that card onto the battlefield if
//	 it has the same name as a permanent."
//
// The caster picks a card in hand as the spell resolves and reveals it (CR
// 701.20a). If a permanent on the battlefield, any player's, has that name,
// the card is put onto the battlefield under the caster's control; otherwise
// it stays in hand, revealed. An empty hand reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a97f2f2a-5a8c-4f8a-99d1-83ebc4b0bdba",
		Name:         "Retraced Image",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			p := ctx.PlayerByID(ctx.Controller())
			if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
				return nil
			}
			cands := make([]uuid.UUID, 0, p.Hand.Size())
			for _, c := range p.Hand.Cards {
				cands = append(cands, c.InstanceID)
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  ctx.Controller(),
				Source:   ctx.Source(),
				Question: "Retraced Image — reveal a card in your hand",
				Cards:    cands,
				Min:      1,
				Max:      1,
				LiveZone: game.ZoneHand,
				ThenKey:  retracedImagePick,
				Asked:    game.NewAskedItem(ctx.Item),
			})
			return nil
		},
	})
}

var retracedImagePick = effects.AskedPick("choose-cards/old-d006-retraced-image-reveal", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	id := r.Picked[0]
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{Player: ctx.Controller(), Source: ctx.Source(), Cards: []uuid.UUID{id},
		Reason: "Retraced Image — reveal a card"})
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	same := false
	for _, perm := range ctx.Game.BattlefieldCardsForEffect() {
		if perm.Name == c.Name {
			same = true
			break
		}
	}
	if !same {
		return nil
	}
	return effects.PutCardsFromZoneTogether(ctx, game.ZoneHand, []uuid.UUID{id}, ctx.Controller(), false)
})
