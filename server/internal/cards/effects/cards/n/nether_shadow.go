package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nether Shadow — Creature — Spirit {B}{B}, 1/1 (Limited Edition Alpha, S82
// OLD batch 901, #5642, seam #6194):
//
//	"Haste
//	 At the beginning of your upkeep, if this card is in your graveyard with
//	 three or more creature cards above it, you may put this card onto the
//	 battlefield."
//
// A graveyard trigger on your upkeep (CR 113.6k, "you" is the owner). The
// intervening "if" (CR 603.4) is the graveyard's order, counting creature
// cards above this one (Game.CountGraveyardCardsAboveForEffect, #6194); it is
// read again as the trigger resolves, and the card must still be there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c358b9e2-524c-434b-b3fa-74d2aa6d1df7",
		Name:            "Nether Shadow",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && netherShadowThreeAbove(g, source.InstanceID)
			}, "Nether Shadow — you may put this card onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					if !netherShadowThreeAbove(g, item.SourceCardID) {
						return nil
					}
					return effects.MayChoice{
						Question: "Nether Shadow — put it onto the battlefield?",
						YesLabel: "Put it onto the battlefield",
						NoLabel:  "Leave it",
						Then:     netherShadowAnswer,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

func netherShadowThreeAbove(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneGraveyard &&
		g.CountGraveyardCardsAboveForEffect(id, game.Card.IsCreature) >= 3
}

var netherShadowAnswer = effects.MayYes("confirm/nether-shadow-return", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	if ctx.IsNewSourceObject(ctx.Source()) || !netherShadowThreeAbove(ctx.Game, ctx.Source()) {
		return nil
	}
	return effects.ReturnThisFromGraveyardToBattlefield(ctx.Game, ctx.Item)
})
