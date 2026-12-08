package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_01_helpers.go — bodies the S9-01 cards share with cards before
// them (S82 seam S9-01, #6479).

// PutALoyaltyCounterOnTheTarget is "put a loyalty counter on target
// planeswalker" as a whole effect: one counter on the first target still
// legal as it resolves (CR 608.2b), nothing when there is none (Commodore
// Guff, Svega, the Unconventional).
func PutALoyaltyCounterOnTheTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := FirstLegalBattlefieldTarget(ctx)
	if id == uuid.Nil {
		return nil
	}
	return AddCounter{Target: id, Kind: game.CounterLoyalty, N: 1}.Apply(ctx)
}

// ShuffleThreeGunkIntoEachOpponentsLibrary is "shuffle three Gunk cards into
// each opponent's library" / "each opponent shuffles three Gunk cards into
// their library" (The Gunky Runner, Fludge, Gunk Guardian): three Gunk token
// cards (DefineGunk) for each opponent, owned by them.
func ShuffleThreeGunkIntoEachOpponentsLibrary(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, opp := range ctx.Opponents() {
		if err := ShuffleGunkInto(ctx, opp, 3); err != nil {
			return err
		}
	}
	return nil
}
