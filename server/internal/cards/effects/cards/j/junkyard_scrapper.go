package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Junkyard Scrapper — Creature — Goblin Artificer {2}{R}, 3/3 (Alchemy: Kamigawa
// S82 GAP7 f098, #6479):
//
//	"Whenever a nontoken artifact you control enters, exile a random nonland
//	 artifact card with lesser mana value from your library. You may cast that
//	 card until the end of your next turn."
//
// The entering artifact's mana value is read as the trigger goes on the stack
// (CR 603.10: the permanent may have left by the time the ability resolves) and
// carried on the item. The card is picked at random from the nonland artifact
// cards in the controller's library with a lesser mana value (the keyed pick
// stream, so a restore replays it) and exiled; the controller may cast it (a
// cast, never a play: a nonland card) until the end of their next turn. An
// empty set of such cards exiles nothing.
//
// No simplification.
func init() {
	const label = "Junkyard Scrapper — exile a random nonland artifact card with lesser mana value from your library; you may cast it until the end of your next turn"
	trigger := effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
		return ok && c.IsArtifact() && !effects.IsToken(c)
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		p := g.PlayerByIDForEffect(item.Controller)
		if p == nil {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range p.Library.Cards {
			if c.IsArtifact() && !c.IsLand() && c.ManaValue() < item.Params.Amount {
				ids = append(ids, c.InstanceID)
			}
		}
		pick := effects.RandomPick(ctx, ids, 1)
		if len(pick) == 0 {
			return nil
		}
		perm := game.CastPermission{
			Player:     item.Controller,
			CastOnly:   true,
			Duration:   g.UntilEndOfYourNextTurnDuration(item.Controller),
			Source:     item.SourceCardID,
			SourceName: "Junkyard Scrapper",
			Label:      "Junkyard Scrapper — cast the exiled card until the end of your next turn",
		}
		return g.ExileCardWithPermissionForEffect(pick[0], perm)
	})
	trigger.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		return junkyardScrapperItem(ev, source, g, label)
	}
	effects.Register(effects.Spec{
		OracleID:     "4e5b0a2a-8fe2-459a-a9c9-12f612679146",
		Name:         "Junkyard Scrapper",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.WithEntryArtifact(trigger, true)},
	})
}

// junkyardScrapperItem files the entering artifact's mana value on the
// trigger as it triggers (Params.Amount), the "lesser mana value" the
// resolution compares against.
func junkyardScrapperItem(ev game.Event, source *game.Card, g *game.Game, label string) *game.StackItem {
	item := game.NewTriggeredItem(source, label)
	if c, ok := g.LookupCardForEffect(ev.CardID); ok {
		item.Params.Amount = c.ManaValue()
	}
	return item
}
