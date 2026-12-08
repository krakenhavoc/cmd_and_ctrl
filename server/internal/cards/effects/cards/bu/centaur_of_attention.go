package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Centaur of Attention — Creature — Centaur Performer {3}{G}{G}, 3/3
// (Unfinity, S82 GAP9 h009, seam S9-03, #6479):
//
//	"When this creature enters, roll five six-sided dice and store those
//	 results on it.
//	 At the beginning of combat on your turn, you may reroll any number of
//	 this creature's stored results.
//	 This creature gets +X/+X, where X is the greatest number of stored
//	 results on it of the same value."
//
// S9-03's stored results (game.Card.StoredDice, game/dice_stored.go): the
// five d6 go through the one dice door and the kept results (CR 706.2) are
// stored on the creature, if it is still the object the ability came from
// (CR 400.7). At the beginning of combat its controller picks the stored
// results to reroll, any number of them or none, and they are rolled
// together through the door; each new result is stored where the old one
// was. The static reads the stored results in layer 7c: the count of the
// most common value (zero with nothing stored, as after it returns as a new
// object).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9590455-974f-4b7c-a1ec-fd52e3ba0618",
		Name:         "Centaur of Attention",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Centaur of Attention — roll five six-sided dice and store those results on it",
				effects.Do(effects.RollDice{Sides: 6, N: 5, Then: centaurOfAttentionStore})),
			effects.AtBeginningOfYourCombat("Centaur of Attention — you may reroll any number of its stored results",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return g.RerollStoredDiceForEffect(item.Controller, item.SourceCardID, 6, "Centaur of Attention")
				}),
		},
		Static: []game.StaticAbility{{
			Label:     "This creature gets +X/+X, where X is the greatest number of stored results on it of the same value.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				n := centaurMostOfOne(source.StoredDice)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}

// centaurOfAttentionStore stores the five results. An on-disk key.
var centaurOfAttentionStore = effects.CardTail("dice/centaur-of-attention-store", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	results := make([]int, len(o.Rolls))
	for i := range o.Rolls {
		results[i] = effects.DiceResultAt(o, i)
	}
	ctx.Game.SetStoredDiceForEffect(ctx.Item.SourceCardID, results)
	return nil
})

// centaurMostOfOne is the greatest number of the results that share
// one value (Centaur of Attention's X): 0 for none.
func centaurMostOfOne(results []int) int {
	counts := map[int]int{}
	best := 0
	for _, v := range results {
		counts[v]++
		best = max(best, counts[v])
	}
	return best
}
