package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Head Games — Sorcery {3}{B}{B} (Onslaught, S82 gap batch d045, #5610):
//
//	"Target opponent puts the cards from their hand on top of their library.
//	 Search that player's library for that many cards. The player puts those
//	 cards into their hand, then shuffles."
//
// The opponent puts their whole hand on top in an order they choose (CR 401.4);
// the count is the cards that went. You then search their library (CR 701.23),
// choosing that many cards (or fewer only if the library holds fewer), they land
// in the opponent's hand, and their library is shuffled. An empty hand puts none
// and you find none; the library is still shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "671a8509-3b6e-499c-a744-ff8b3c2b6e6a",
		Name:         "Head Games",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(item.Targets[0]) {
				return nil
			}
			victim := item.Targets[0].ID
			hand := effects.AllHandCardIDs(ctx.Game, victim)
			if len(hand) == 0 {
				return headGamesSearch(ctx, victim, 0)
			}
			return effects.PutInLibraryInAnyOrder{
				Chooser:   victim,
				Cards:     hand,
				From:      game.ZoneHand,
				Placement: game.LibraryPlaceTop,
				Label:     "Head Games — put your hand on top of your library",
				ThenTail:  effects.WithCarry(ctx.ItemTail(headGamesPlaced), hand...),
			}.Apply(ctx)
		},
	})
}

// headGamesPlaced is the clause after the hand is on top: search for that many
// cards. An on-disk key: never renamed, never reused.
var headGamesPlaced = effects.CardTail("then/head-games-search", func(ctx *effects.Context, o game.TailOutcome) error {
	if ctx.Item == nil || len(ctx.Item.Targets) == 0 {
		return nil
	}
	return headGamesSearch(ctx, ctx.Item.Targets[0].ID, len(o.Tail.Carry))
})

// headGamesSearch searches the victim's library for n cards, puts them into the
// victim's hand and shuffles that library.
func headGamesSearch(ctx *effects.Context, victim uuid.UUID, n int) error {
	if n <= 0 {
		return ctx.Game.ShuffleLibraryForEffect(victim)
	}
	return effects.SearchLibrary{
		Player:       ctx.Controller(),
		LibraryOwner: victim,
		Dest:         game.ZoneHand,
		Limit:        n,
		Shuffle:      true,
		Source:       ctx.Source(),
		Reason:       "Head Games — search that player's library for that many cards",
	}.Apply(ctx)
}
