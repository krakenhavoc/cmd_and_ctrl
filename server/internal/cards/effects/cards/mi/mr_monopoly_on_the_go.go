package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mr. Monopoly, On the Go — Legendary Planeswalker — Monopoly {3}{R},
// loyalty 5 (Unknown Event playtest):
//
//	"0: Roll a six-sided die. Put a number of loyalty counters on Mr.
//	 Monopoly equal to the result.
//	 −2: Heist! — Exile the top two cards of target opponent's library.
//	 Until end of turn, you may play those cards, and mana of any type
//	 can be spent to cast them.
//	 −4: Shut Down! — Destroy target artifact.
//	 −40: Pass Go — Create 200 Treasure tokens."
//
// The 0 ability is a roll through the dice door whose tail adds that many
// loyalty counters to the planeswalker, if it is still the permanent that
// rolled. The −2 is an ordinary impulse exile of the targeted opponent's
// top two cards, played by you, mana of any type (CR 609.4b) for casting
// them. "Heist!", "Shut Down!" and "Pass Go" are the printed ability words
// and carry no rules of their own. The −40 needs 40 loyalty counters (CR
// 606.6), which only the 0 ability's rolls can get it to.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9537cca4-7c58-4f89-95f0-f5186d04c025",
		Name:            "Mr. Monopoly, On the Go",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 5,
		Activated: []effects.ActivatedAbility{
			{
				Label:  "0: Roll a six-sided die. Put a number of loyalty counters on Mr. Monopoly equal to the result.",
				Cost:   effects.LoyaltyCost(0),
				Effect: effects.Do(effects.RollDice{Sides: 6, N: 1, Then: mrMonopolyRolled}),
			},
			{
				Label:   "−2: Heist! — Exile the top two cards of target opponent's library. Until end of turn, you may play those cards, and mana of any type can be spent to cast them.",
				Cost:    effects.LoyaltyCost(-2),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.TargetedPlayer(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.ExileTopWithPermission{From: opp, GrantTo: item.Controller, N: 2, AnyType: true}.Apply(ctx)
				},
			},
			{
				Label:   "−4: Shut Down! — Destroy target artifact.",
				Cost:    effects.LoyaltyCost(-4),
				Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
				Effect:  effects.DestroyFirstLegalTarget,
			},
			{
				Label:  "−40: Pass Go — Create 200 Treasure tokens.",
				Cost:   effects.LoyaltyCost(-40),
				Effect: effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 200}),
			},
		},
	})
}

// mrMonopolyRolled is the 0 ability after the die: that many loyalty
// counters on Mr. Monopoly.
var mrMonopolyRolled = effects.DiceTail("dice/s82-old-f020-mr-monopoly-loyalty", func(ctx *effects.Context, rolls []int) error {
	return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterLoyalty, N: rolls[0]}.Apply(ctx)
})
