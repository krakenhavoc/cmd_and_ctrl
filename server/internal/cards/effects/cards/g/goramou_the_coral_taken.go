package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goramou the Coral-Taken — Legendary Creature — Shark {1}{R}{G}, 3/4
// (Nauctis: The Sunken Realm, #6479):
//
//	"When Goramou enters, create a Blood token. (It's an artifact with "{1},
//	 {T}, Discard a card, Sacrifice this token: Draw a card.")
//	 Whenever you discard one or more land cards, you may exile one of them
//	 from your graveyard. If you do, put that card onto the battlefield tapped
//	 at the beginning of the next end step."
//
// The second ability is one trigger per batch of discards (CR 603.2c): it
// settles once the discard is over (ThatManyEvents) and the settled event
// carries the land cards you discarded (game.Event.CardIDs). As it resolves
// you may pick one of them that is still in your graveyard; it is exiled, and
// a delayed trigger (CR 603.7) puts that card onto the battlefield tapped at
// the beginning of the next end step. Nothing comes back if the card left
// exile in the meantime.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b77b14d-7c85-4eb5-87b4-542a88957242",
		Name:         "Goramou the Coral-Taken",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Goramou the Coral-Taken — create a Blood token", effects.Do(effects.S82Vow03CreateBlood(1))),
			effects.WithAtBatchEnd(effects.On(game.EventDiscardCard, effects.YouDiscardedALandCard,
				"Goramou the Coral-Taken — you may exile one of the discarded land cards; put it onto the battlefield tapped at the next end step",
				goramouOfferExile), effects.ThatManyEvents()),
		},
	})
}

// goramouPick exiles the land card the controller picked and schedules its
// return. An on-disk key: never renamed, never reused.
var goramouPick = effects.AskedPick("choose-cards/goramou-exile-a-discarded-land", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return effects.ExileCardsThenScheduleReturnWithBody(ctx, r.Picked[:1],
		"Goramou the Coral-Taken — put the exiled land card onto the battlefield tapped", effects.ReturnExiledLandsTappedBody)
})

func goramouOfferExile(g *game.Game, item *game.StackItem) error {
	lands := effects.SettledBatchCardsIn(g, item, game.ZoneGraveyard, item.Controller, game.Card.IsLand)
	if len(lands) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Goramou the Coral-Taken — exile one of the discarded land cards? It enters tapped at the next end step.",
		Cards:    lands,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneGraveyard,
		ThenKey:  goramouPick,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}
