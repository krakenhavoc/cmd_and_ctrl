package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Once More with Feeling — Sorcery {W}{W}{W}{W} (Unglued, S82 GAP7 f269, #6479):
//
//	"Exile all permanents and all cards from all graveyards. Each player
//	 shuffles their hand into their library, then draws seven cards. Each
//	 player's life total becomes 10. Exile Once More with Feeling.
//	 DCI ruling — A deck can have only one card named Once More with Feeling."
//
// Six instructions in printed order (CR 608.2c), each its own step so a
// commander prompt on a tuck pauses the rest: the permanent sweep, one batch
// exiling every graveyard card, every hand shuffled into its library, then
// every player draws seven, every life total becomes 10 (a gain or loss of
// the difference, CR 119.5), and the spell exiles itself. The DCI ruling is a
// deck-construction limit; Commander decks are singleton already (CR 903.5b),
// so nothing here enforces it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da286f5d-6fc9-498f-9629-b4dcb02d1a01",
		Name:         "Once More with Feeling",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile}},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.ExileAllMatching{Match: effects.Permanent()}.Apply(ctx)
			}),
			effects.Instruction(f269ExileAllGraveyardCards),
			effects.Instruction(f269ShuffleEachHandIntoLibrary),
			effects.Instruction(f269EachPlayerDrawsSeven),
			effects.Instruction(f269EachPlayerLifeBecomesTen),
			effects.Instruction(f269ExileThisSpell),
		),
	})
}

// --- Once More with Feeling (S82 GAP7 f269, #6479) ---

// f269ExileAllGraveyardCards is "exile all cards from all graveyards", one
// simultaneous batch whose ids are read before anything moves.
func f269ExileAllGraveyardCards(ctx *effects.Context) error {
	var ids []uuid.UUID
	for _, p := range ctx.Game.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	ctx.Game.ExileCardsForEffect(ids)
	return nil
}

// f269ShuffleEachHandIntoLibrary is "each player shuffles their hand into
// their library": every seat in turn order puts their hand into their own
// library as one exit and shuffles. A commander in a hand gets its CR 903.9b
// offer, which can pause the tuck, so the next seat waits on a registered
// tail; the draw is the spell's next step.
func f269ShuffleEachHandIntoLibrary(ctx *effects.Context) error {
	return f269ShuffleSeats(ctx.Game, effects.ApnapPlayers(ctx.Game))
}

func f269ShuffleSeats(g *game.Game, remaining []uuid.UUID) error {
	if len(remaining) == 0 {
		return nil
	}
	id, rest := remaining[0], remaining[1:]
	return g.TuckCardsToLibraryKeyedForEffect(effects.AllHandCardIDs(g, id), game.TuckOptions{},
		game.KeyedTail{Ref: f269ShuffleNext, Player: id, Carry: rest})
}

var f269ShuffleNext game.TailRef

func init() {
	f269ShuffleNext = game.RegisterTail("then/f269-shuffle-hand-next", func(g *game.Game, o game.TailOutcome) error {
		if err := g.ShuffleLibraryForEffect(o.Tail.Player); err != nil {
			return err
		}
		return f269ShuffleSeats(g, o.Tail.Carry)
	})
}

// f269EachPlayerDrawsSeven is "then draws seven cards" for every player in
// turn order, once every shuffle has landed.
func f269EachPlayerDrawsSeven(ctx *effects.Context) error {
	return effects.EchoOfEonsDrawEach(ctx.Game, effects.ApnapPlayers(ctx.Game))
}

// f269EachPlayerLifeBecomesTen is "each player's life total becomes 10"
// (CR 119.5), a gain or a loss of the difference, in turn order.
func f269EachPlayerLifeBecomesTen(ctx *effects.Context) error {
	for _, id := range effects.ApnapPlayers(ctx.Game) {
		if err := effects.B31LifeBecomes(ctx, id, 10); err != nil {
			return err
		}
	}
	return nil
}

// f269ExileThisSpell is "Exile <this spell>" as the last step of its resolution.
func f269ExileThisSpell(ctx *effects.Context) error {
	return ctx.Game.ExileCardForEffect(ctx.Item.SourceCardID)
}
