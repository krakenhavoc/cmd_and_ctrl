package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Citystalker Connoisseur — Creature — Vampire {3}{B}, 3/3 (Alchemy:
// Innistrad, S82 GAP7 f097, #6479):
//
//	"Deathtouch
//	 When this creature enters, target opponent discards a nonland card with
//	 the greatest mana value among cards in their hand. Create a Blood token."
//
// The discarding player chooses, as CR 701.9a has it, among the nonland cards
// whose mana value ties for the greatest in the whole hand
// (DiscardPrompt.NonlandGreatestManaValue). A hand with no nonland card
// discards nothing; the Blood token is made either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d4b9f9c2-f78e-4f1f-b189-81c84a9013a9",
		Name:            "Citystalker Connoisseur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Citystalker Connoisseur — target opponent discards a nonland card with the greatest mana value among cards in their hand; create a Blood token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							g.QueueDiscardChoiceForEffect(game.DiscardPrompt{
								Player:                   t.ID,
								Source:                   item.SourceCardID,
								N:                        1,
								NonlandGreatestManaValue: true,
								Question:                 "Citystalker Connoisseur — discard a nonland card with the greatest mana value among cards in your hand",
							})
						}
					}
					return effects.CreateToken{Template: effects.BloodToken(), N: 1}.Apply(ctx)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
