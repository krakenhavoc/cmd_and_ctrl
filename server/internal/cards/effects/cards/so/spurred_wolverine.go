package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spurred Wolverine — Creature — Wolverine Beast {4}{R}, 3/2 (Onslaught, S82, #5610):
//
//	"Tap two untapped Beasts you control: Target creature gains first strike
//	 until end of turn."
//
// Aphetto Grifter's tap-two cost over Beasts (the Wolverine is a Beast and may
// be one of the two); the target is any creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "245b62a8-b606-4106-87c3-a60ce3e16906",
		Name:         "Spurred Wolverine",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "Tap two untapped Beasts you control: Target creature gains first strike until end of turn.",
			Purpose: effects.ForTargets(game.TargetPurpose{
				Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Keywords: []string{"first strike"}},
			}),
			Cost:    effects.TapNUntapped(2, "two untapped Beasts you control", "Beast"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetCard {
						return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"first strike"}, Label: "Spurred Wolverine — first strike"}.Apply(ctx)
					}
				}
				return nil
			},
		}},
	})
}
