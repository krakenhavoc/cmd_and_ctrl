package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dungeon Master — Legendary Planeswalker — Dungeon Master {2}{W}{U},
// loyalty 1d4+1 (HarperPrism promo):
//
//	"+1: Target opponent creates a 1/1 black Skeleton creature token with
//	 "When this creature dies, each opponent gains 2 life."
//	 +1: Roll a d20. If you roll a 1, skip your next turn. If you roll a
//	 12 or higher, draw a card.
//	 −6: You get an adventuring party. (Your party is a 3/3 red Fighter
//	 with first strike, a 1/1 white Cleric with lifelink, a 2/2 black
//	 Rogue with hexproof, and a 1/1 blue Wizard with flying.)"
//
// The starting loyalty is S8-05's entry roll: one d4 plus 1 loyalty
// counters as it enters (EntryRoll{Sides: 4, N: 1, Counters: loyalty,
// Plus: 1}), however it enters. Every token here is one the card's own
// text describes in full (S82 seams S8-36 and S9-01, Q18 (a)):
//
//   - the Skeleton is created by, and so controlled by, the target
//     opponent; its "each opponent" is that player's opponents, read as the
//     death trigger resolves (Dungeon Master's controller among them);
//   - "you get an adventuring party" is its reminder text's four creature
//     tokens, created under your control.
//
// The d20 is a real roll (RollDice), so a modifier or a reroll applies
// before the result is read (CR 706.2).
//
// No simplification.
func init() {
	const oracle = "6bbd0bf6-cb22-431f-be1b-e76febf68cfc"
	skeleton := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "dungeon-master-skeleton",
		Card: game.Card{Name: "Skeleton", TypeLine: "Token Creature — Skeleton", Power: 1, Toughness: 1, Colors: []string{"B"}},
		Text: "When this creature dies, each opponent gains 2 life.",
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Skeleton — each opponent gains 2 life", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, opp := range ctx.Opponents() {
					if err := (effects.GainLife{Player: opp, Amount: 2}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}),
		},
	})
	party := []game.Card{
		effects.SelfDefinedTokenRow("3/3 red Fighter with first strike", oracle),
		effects.SelfDefinedTokenRow("1/1 white Cleric with lifelink", oracle),
		effects.SelfDefinedTokenRow("2/2 black Rogue with hexproof", oracle),
		effects.SelfDefinedTokenRow("1/1 blue Wizard with flying", oracle),
	}
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Dungeon Master",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("Dungeon Master enters with 1d4+1 loyalty counters.",
				game.EntryRoll{Sides: 4, N: 1, Counters: game.CounterLoyalty, Plus: 1}),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Target opponent creates a 1/1 black Skeleton creature token with \"When this creature dies, each opponent gains 2 life.\"",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.TargetedPlayer(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return g.CreateTokenForEffect(opp, ctx.TextToken(skeleton), 1)
				},
			},
			{
				Label:  "+1: Roll a d20. If you roll a 1, skip your next turn. If you roll a 12 or higher, draw a card.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.RollDice{Sides: 20, N: 1, Then: dungeonMasterRolled}),
			},
			{
				Label:   "−6: You get an adventuring party.",
				Cost:    effects.LoyaltyCost(-6),
				Purpose: game.Purpose{Tokens: 4},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, tok := range party {
						if err := g.CreateTokenForEffect(item.Controller, ctx.TextToken(tok), 1); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
}

// dungeonMasterRolled reads the d20: a 1 skips your next turn, 12 or
// higher draws a card. An on-disk key: never renamed, never reused.
var dungeonMasterRolled = effects.DiceTail("dice/dungeon-master-d20", func(ctx *effects.Context, rolls []int) error {
	switch {
	case len(rolls) == 0:
		return nil
	case rolls[0] == 1:
		return effects.SkipYourNextTurns{}.Apply(ctx)
	case rolls[0] >= 12:
		return effects.DrawCards{N: 1}.Apply(ctx)
	}
	return nil
})
