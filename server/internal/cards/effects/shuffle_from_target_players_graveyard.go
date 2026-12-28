package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ShuffleGraveyardCardsIn is "shuffle those cards from the graveyard into the
// library": the ids still in a graveyard go to their owners' libraries, then
// each of `players` shuffles. The shuffle is the move's tail, so it waits for
// a commander's owner to choose the library or the command zone (CR 903.9b).
func ShuffleGraveyardCardsIn(g *game.Game, ids []uuid.UUID, players ...uuid.UUID) error {
	return g.TuckCardsToLibraryKeyedForEffect(StillInAGraveyard(g, ids), game.TuckOptions{},
		game.KeyedTail{Ref: ThenShuffleEachCarried, Carry: players})
}

// StillInAGraveyard is the ids that are in a graveyard now, in order.
func StillInAGraveyard(g *game.Game, ids []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
			out = append(out, id)
		}
	}
	return out
}

// thenShuffleGraveyardThenDraw is the two instructions of
// ShuffleGraveyardInThenDraw. An on-disk key: never renamed, never reused.
var thenShuffleGraveyardThenDraw = RegisterThenSteps("steps/shuffle-graveyard-in-then-draw",
	Instruction(func(ctx *Context) error {
		rec := ctx.StepRecord("shuffle-graveyard-in-then-draw")
		if len(rec.IDs) == 0 {
			return nil
		}
		return FinaleShuffleGraveyardIntoLibrary(ctx, rec.IDs[0])
	}),
	Instruction(func(ctx *Context) error {
		rec := ctx.StepRecord("shuffle-graveyard-in-then-draw")
		if len(rec.Ns) == 0 {
			return nil
		}
		return DrawCards{N: rec.Ns[0]}.Apply(ctx)
	}),
)

// ShuffleGraveyardInThenDraw is "<player> shuffles their graveyard into their
// library", then the effect's controller draws n cards. The draw waits for a
// commander in that graveyard to be placed (CR 608.2c, 903.9b).
func ShuffleGraveyardInThenDraw(ctx *Context, player uuid.UUID, n int) error {
	ctx.RecordStep("shuffle-graveyard-in-then-draw", []uuid.UUID{player}, n)
	return thenShuffleGraveyardThenDraw.Run(ctx)
}

// TargetPlayerShufflesTheirCards is "target player shuffles up to N target
// cards from their graveyard into their library" (#4862), over one target
// group: the player picked in playerSlot and the cards picked in cardSlot,
// a FromTargetPlayersGraveyard clause.
//
// The rulings decide the edges. An illegal player performs no action, so
// nothing moves and nothing is shuffled, even if the cards are still legal
// (Memory's Journey). A legal player shuffles their library even when no
// card was picked or every picked card has left the graveyard (Quandrix
// Command, Gaea's Blessing). A card that has left the graveyard is an
// illegal target and stays where it is (CR 608.2b).
func TargetPlayerShufflesTheirCards(ctx *Context, group []game.TargetRef, playerSlot, cardSlot int) error {
	var player game.TargetRef
	found := false
	for _, t := range group {
		if t.Slot == playerSlot && t.Kind == game.TargetPlayer {
			player, found = t, true
			break
		}
	}
	if !found || !ctx.IsTargetLegal(player) {
		return nil
	}
	var ids []uuid.UUID
	for _, t := range group {
		if t.Slot == cardSlot && t.Kind == game.TargetCard && ctx.IsTargetLegal(t) {
			ids = append(ids, t.ID)
		}
	}
	return ShuffleGraveyardCardsIn(ctx.Game, ids, player.ID)
}
