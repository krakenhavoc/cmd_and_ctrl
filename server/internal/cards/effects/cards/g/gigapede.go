package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gigapede — Creature — Insect {3}{G}{G}, 6/1 (Onslaught):
//
//	"Shroud
//	 At the beginning of your upkeep, if this card is in your graveyard, you
//	 may discard a card. If you do, return this card to your hand."
//
// Arden Angel's upkeep trigger from the graveyard (CR 603.4: it is
// checked again as the ability resolves), with Battlefield Scavenger's
// optional discard whose answer decides the rest: the card returns only
// when something was discarded and this is still the same object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9be31785-2975-424f-aada-25ee2a0bf6d8",
		Name:            "Gigapede",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shroud"},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.AtYourUpkeep("Gigapede — you may discard a card; if you do, return this card from your graveyard to your hand",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.CardObjectStillInGraveyard(g, item) {
						return nil
					}
					return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						N:        1,
						UpTo:     true,
						Question: "Gigapede — you may discard a card; if you do, return Gigapede to your hand",
						Asked:    game.NewAskedItem(item),
					}, gigapedeDiscarded, nil)
				})),
		},
	})
}

// gigapedeDiscarded is "If you do, return this card to your hand": the
// card goes back only when a card was discarded and Gigapede is still the
// object that was in the graveyard. An on-disk key: never renamed, never
// reused.
var gigapedeDiscarded = game.RegisterDiscardThen("choose-cards/s82-old-d043-gigapede-discarded", func(g *game.Game, r game.DiscardsDone) error {
	if r.Discarded.Count() == 0 || r.Item == nil || !effects.CardObjectStillInGraveyard(g, r.Item) {
		return nil
	}
	return effects.ReturnThisCardFromYourGraveyardToYourHand(g, r.Item)
})
