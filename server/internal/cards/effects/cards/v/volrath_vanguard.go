package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Volrath — Vanguard (Vanguard, hand +2, life -3):
//
//	"Whenever a creature you control is put into your graveyard from the battlefield, you may put it on top of your library."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232). A dies watcher narrowed to a creature its owner also owns (it went to "your" graveyard). On resolution the card is still the one that died if it sits in the graveyard (CR 400.7); a token has ceased to exist and nothing is asked.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d44cecaf-3b28-4f5c-9bb8-39b218b70a33",
		Name:         "Volrath",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				if !effects.ACreatureYouControlDied(ev, source, lki, g) {
					return false
				}
				dead, ok := g.LookupCardForEffect(ev.CardID)
				return ok && dead.Owner == source.Controller
			}, "Volrath — you may put it on top of your library",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.DiedCardStillInGraveyard(ctx, item.Trigger.Event.CardID) {
						return nil
					}
					return effects.MayChoice{
						Question: "Volrath — put it on top of your library?",
						YesLabel: "Put it on top",
						NoLabel:  "Leave it",
						Then:     volrathAnswer,
					}.Apply(ctx)
				})),
		},
	})
}

// volrathAnswer puts the creature card that died on top of its owner's
// library, if it is still in the graveyard. An on-disk key.
var volrathAnswer = effects.MayYes("confirm/volrath-vanguard-top-of-library", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	id := ctx.Trigger().Event.CardID
	if !effects.DiedCardStillInGraveyard(ctx, id) {
		return nil
	}
	return ctx.Game.TuckToLibraryForEffect(id, false)
})
