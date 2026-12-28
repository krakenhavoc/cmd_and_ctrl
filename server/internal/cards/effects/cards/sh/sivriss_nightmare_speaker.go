package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sivriss, Nightmare Speaker — {3}{B} Legendary Creature — Snake Cleric
// Warlock 3/3
//
//	"{T}, Sacrifice another creature or an artifact: For each opponent, you
//	 mill a card, then return that card from your graveyard to your hand
//	 unless that player pays 3 life.
//	 Choose a Background"
func init() {
	sivrissMilled = effects.CardTail("gap-b213/sivriss-milled", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		var milled []uuid.UUID
		for _, id := range o.IDs {
			if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
				milled = append(milled, id)
			}
		}
		if len(milled) > 0 {
			if err := (effects.B23PayLifeUnless{
				Chooser:  o.Tail.Carry[0],
				Life:     3,
				Question: "Sivriss, Nightmare Speaker — pay 3 life? If you don't, its controller returns the milled card to their hand.",
				Else:     sivrissReturn,
				Carry:    milled,
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return sivrissMillFor(ctx, o.Tail.Carry[1:])
	})
	effects.Register(effects.Spec{
		OracleID:     "ed15a3c4-110e-4f08-bf09-fabbf5b4eeb9",
		Name:         "Sivriss, Nightmare Speaker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice another creature or an artifact: For each opponent, you mill a card, then return that card from your graveyard to your hand unless that player pays 3 life.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost: effects.Plus(effects.TapCost(),
				effects.SacrificeAnotherN(1, "another creature or an artifact", effects.Or(effects.Creature(), effects.Artifact()))),
			Effect: sivrissMillThenReturnUnlessPaid,
		}},
	})
}

// sivrissMillThenReturnUnlessPaid is "For each opponent, you mill a
// card, then return that card from your graveyard to your hand unless that
// player pays 3 life" (Sivriss, Nightmare Speaker): per opponent in turn
// order the controller mills the top card of their library, and that
// opponent is asked to pay 3 life. A decline, or life they cannot pay
// (CR 119.4), returns the card if it is still in the graveyard. A card that
// was not milled (an empty library, or a replacement) gives that opponent
// nothing to pay for.
func sivrissMillThenReturnUnlessPaid(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return sivrissMillFor(ctx, ctx.Opponents())
}

// sivrissMillFor mills for the first of the opponents still to come;
// the mill's tail asks that one and goes on to the next.
func sivrissMillFor(ctx *effects.Context, opponents []uuid.UUID) error {
	if len(opponents) == 0 {
		return nil
	}
	return effects.MillToZone{Player: ctx.Controller(), N: 1, ThenTail: effects.WithCarry(ctx.ItemTail(sivrissMilled), opponents...)}.Apply(ctx)
}

// sivrissMilled asks the opponent about what was milled for them: each
// card, if a doubler milled more than one (CR 701.17d). An on-disk key: never
// renamed, never reused.
var sivrissMilled game.TailRef

// sivrissReturn is the decline: each milled card still in the
// graveyard goes to its owner's hand. An on-disk key: never renamed, never
// reused.
var sivrissReturn = effects.PayUnlessElse("pay-unless/gap-b213-sivriss-return", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	for _, id := range r.Carry {
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
