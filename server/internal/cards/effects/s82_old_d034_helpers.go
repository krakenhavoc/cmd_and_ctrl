package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d034_helpers.go — shared shapes of gap batch d034 (S82 OLD, #5609).
// A file of its own, so concurrent batches never collide.

// OldD034SacrificeALand is "sacrifice a land" as the rider of a trigger
// (Goblin Firebug): its controller chooses which land as it resolves, and
// nothing happens with none.
func OldD034SacrificeALand(question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		lands := LandsControlledByPlayer(g, ctx.Controller())
		if len(lands) == 0 {
			return nil
		}
		return SacrificeChoice{Player: ctx.Controller(), Candidates: lands, Question: question}.Apply(ctx)
	}
}

// OldD034TapTwoOtherBirds is "Tap two untapped Birds you control" as the part
// of a cost that follows {T} (Keeper of the Nine Gales): the source has already
// tapped for {T}, so it can't be one of the two (CR 118.3).
func OldD034TapTwoOtherBirds() game.AbilityCost {
	label := "two untapped Birds you control"
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:         2,
		Filter:        TargetPermanent(label, Creature(), OfCreatureType("Bird")),
		ExcludeSource: true,
		Label:         label,
	}}
}

// OldD034ReturnZombiesFromGraveyards is "return all Zombie cards from all
// graveyards to their owners' hands" (Infernal Caretaker): every seat's
// graveyard is read as the ability resolves.
func OldD034ReturnZombiesFromGraveyards(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, id := range AllGraveyardsCardIDs(ctx, func(c game.Card) bool { return c.HasSubtypeWord("Zombie") }) {
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// OldD034UpkeepPlayerHasAtMostCards is the "if that player has N or fewer
// cards in hand" of a trigger on an opponent's upkeep: the player is the
// upkeep's, read off the trigger's event.
func OldD034UpkeepPlayerHasAtMostCards(n int) func(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	return func(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
		player := NewContext(g, item).Trigger().Event.Actor
		if player == uuid.Nil || CardsInHand(g, player) > n {
			return uuid.Nil, false
		}
		return player, true
	}
}
