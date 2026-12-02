package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hellhole Rats — Creature — Rat {2}{B}{R}, 2/2 (Dissension, S82 OLD gap d071,
// #5598):
//
//	"Haste
//	 When this creature enters, target player discards a card. This creature
//	 deals damage to that player equal to that card's mana value."
//
// The target player chooses the discard (CR 701.9b), and the damage follows the
// keyed discard (Blast of Genius's shape): the Rats, by last-known information,
// deal damage equal to the discarded card's mana value (0 for a land or a card
// with no cost) to that player, if the target is still legal. An empty hand
// discards nothing and so deals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7491e0bf-8335-44e4-8e05-b9a737a0f2e7",
		Name:            "Hellhole Rats",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Hellhole Rats — target player discards a card; it deals damage to that player equal to that card's mana value",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					victim := effects.TargetedPlayer(ctx)
					if victim == uuid.Nil {
						return nil
					}
					return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player:   victim,
						Source:   item.SourceCardID,
						N:        1,
						Question: "Hellhole Rats — discard a card",
						Asked:    game.NewAskedItem(item),
					}, hellholeRatsDiscarded, nil)
				}), effects.TargetPlayer("target player")),
		},
	})
}

var hellholeRatsDiscarded = game.RegisterDiscardThen("choose-cards/s82-old-d071-hellhole-rats-damage", func(g *game.Game, r game.DiscardsDone) error {
	discarded := r.Discarded.Cards()
	if r.Item == nil || len(discarded) == 0 || len(r.Item.Targets) == 0 {
		return nil
	}
	card, ok := g.LookupCardForEffect(discarded[0])
	if !ok {
		return nil
	}
	ctx := effects.NewContext(g, r.Item)
	target := r.Item.Targets[0]
	if !ctx.IsTargetLegal(target) {
		return nil
	}
	n := card.ManaValue()
	if n <= 0 {
		return nil
	}
	return effects.DealDamage{Source: r.Item.SourceCardID, Target: target.ID, Amount: n}.Apply(ctx)
})
