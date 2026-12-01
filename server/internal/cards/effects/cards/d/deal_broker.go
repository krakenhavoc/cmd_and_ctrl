package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Deal Broker — Artifact Creature — Construct {3}, 2/3 (Conspiracy, #5557):
//
//	"Draft this card face up.
//	 Immediately after the draft, you may reveal a card in your card
//	 pool. Each other player may offer you one card in their card pool in
//	 exchange. You may accept any one offer.
//	 {T}: Draw a card, then discard a card."
//
// The draft-time lines are C2's draft's (internal/draft/conspiracy_trade.go,
// #6102, CR 905.2c): a trade at the start of the build. The activated
// ability is a loot (Bonded Fetch's).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1269f7dc-a5d6-48e9-8887-b581ce38c204",
		Name:         "Deal Broker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw a card, then discard a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.LootOne(g, item, 1)
			},
		}},
	})
}
