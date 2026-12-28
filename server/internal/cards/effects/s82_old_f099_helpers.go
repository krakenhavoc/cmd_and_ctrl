package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// DiscardGreatestManaValueCard is "<player> discards a card with the greatest
// mana value among cards in their hand" (Intruder's Inquisition): the
// discarding player chooses among the cards whose mana value ties for the
// greatest in the hand (no prompt when one card does), and `then` runs once
// the card has been discarded.
func DiscardGreatestManaValueCard(ctx *Context, player uuid.UUID, then game.KeyedTail) error {
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || len(p.Hand.Cards) == 0 {
		return nil
	}
	most := 0
	for _, c := range p.Hand.Cards {
		most = max(most, c.ManaValue())
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.ManaValue() == most {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 1 {
		return ctx.Game.DiscardCardsKeyedForEffect(player, ids, ctx.Source(), then)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   ctx.Source(),
		Question: "Discard a card with the greatest mana value among cards in your hand",
		Cards:    ids,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneHand,
		ThenKey:  greatestManaValueDiscarded,
	})
	return nil
}

// greatestManaValueDiscarded discards the pick. An on-disk key: never renamed,
// never reused.
var greatestManaValueDiscarded = game.RegisterChooseCardsThen("choose-cards/discard-greatest-mana-value", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(r.Chooser, r.Picked, r.Source, game.KeyedTail{})
})

// YouArentTheStartingPlayer is "you aren't (weren't) the starting player"
// (Shove Aside, Surgical Metamorph): g.StartingSeat is the seat that took the
// game's first turn; with none recorded, nobody is the starting player.
func YouArentTheStartingPlayer(g *game.Game, you uuid.UUID) bool {
	if g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) {
		return true
	}
	return g.Seats[g.StartingSeat].ID != you
}
