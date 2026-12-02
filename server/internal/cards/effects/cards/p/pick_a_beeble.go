package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pick-a-Beeble — Artifact — Attraction (Unfinity):
//
//	"Visit — Roll a six-sided die. Put a number of luck counters on
//	 Pick-a-Beeble equal to the result and create a Treasure token.
//	 Then if there are six or more luck counters on Pick-a-Beeble, claim
//	 the prize!
//	 Prize — Create two Treasure tokens, then sacrifice Pick-a-Beeble
//	 and open an Attraction."
//
// The roll goes through the one dice door, so a replacement of the roll
// applies and the rest waits for it (pickABeebleVisit). The luck counters
// are counted as the die's answer is applied, so an Attraction that has
// left the battlefield by then has none and claims nothing (CR 608.2b).
// The prize is performed as part of the visit ability (CR 702.159b) and
// announces the claim (game.EventClaimPrize).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43ce339e-c595-4215-bdb3-d93d0808417e",
		Name:         "Pick-a-Beeble",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Pick-a-Beeble", effects.Do(effects.RollDice{Sides: 6, N: 1, Then: pickABeebleVisit})),
		},
	})
}

// pickABeebleVisit is the visit after the die: the counters and the
// Treasure, then the prize if there are six or more luck counters.
var pickABeebleVisit = effects.DiceTail("dice/pick-a-beeble-visit", func(ctx *effects.Context, rolls []int) error {
	g, item := ctx.Game, ctx.Item
	if err := (effects.AddCounter{Target: ctx.Source(), Kind: "luck", N: rolls[0]}).Apply(ctx); err != nil {
		return err
	}
	if err := effects.TreasureTokens(g, ctx.Controller(), 1); err != nil {
		return err
	}
	if c, ok := g.LookupCardForEffect(ctx.Source()); !ok || c.Counters["luck"] < 6 || ctx.SourceLeftBattlefield(ctx.Source()) {
		return nil
	}
	return effects.ClaimThePrize(g, item, pickABeebleTreasuresThenOpen)
})

// pickABeebleTreasuresThenOpen is the prize: two Treasures, then
// sacrifice this Attraction and open an Attraction.
func pickABeebleTreasuresThenOpen(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := effects.TreasureTokens(g, ctx.Controller(), 2); err != nil {
		return err
	}
	if err := effects.SacrificeThisIfStillOnBattlefield(g, item); err != nil {
		return err
	}
	return effects.OpenAttractions{N: 1}.Apply(ctx)
}
