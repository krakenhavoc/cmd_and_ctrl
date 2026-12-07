package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f239_helpers.go — bodies two spells print twice: the card in a
// set and its Unknown Event spell commander (S82 GAP7 batch f239, #6479).

// ShuffleTargetsGraveyardThenDraw is Clear the Mind's body: "Target player
// shuffles their graveyard into their library. Draw a card." The target's
// graveyard goes into the target's library and is shuffled; the spell's
// controller then draws, whoever the target was. A target that is no longer
// legal makes the whole spell do nothing (CR 608.2b).
func ShuffleTargetsGraveyardThenDraw(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(item.Targets[0]) {
		return nil
	}
	if err := FinaleShuffleGraveyardIntoLibrary(ctx, item.Targets[0].ID); err != nil {
		return err
	}
	return DrawCards{N: 1}.Apply(ctx)
}

// TwoHumansOrFiveAtFatefulHour is Gather the Townsfolk's body: "Create two
// 1/1 white Human creature tokens. Fateful hour — If you have 5 or less
// life, create five of those tokens instead." Your life total is read as the
// spell resolves.
func TwoHumansOrFiveAtFatefulHour(item *game.StackItem, ctx *Context) error {
	n := 2
	if p := ctx.Game.PlayerByIDForEffect(item.Controller); p != nil && p.Life <= 5 {
		n = 5
	}
	return CreateToken{Template: TokenCard("1/1 white Human"), N: n}.Apply(ctx)
}
