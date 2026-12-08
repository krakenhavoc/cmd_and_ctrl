package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boareskyr Tollkeeper — Creature — Orc Knight {1}{W}, 3/1 (Alchemy Horizons:
// Baldur's Gate, S82 GAP8 g006, #6479):
//
//	"When this creature enters, target opponent reveals all creature and land
//	 cards in their hand. Choose one of them. That card perpetually gains
//	 'This permanent enters tapped.'"
//
// Only the creature and land cards are revealed. The pick is the controller's
// choice (not a target). The gained ability is a bundle this card registers
// (ADR 0093), granted perpetually (S7-04): its entry replacement is read by the
// replacement pipeline as the card enters from any zone (game/
// perpetual_entry.go), so a land played or a creature cast enters tapped.
//
// No simplification.
func init() {
	const key = "boareskyr-tollkeeper/enters-tapped"
	then := effects.Gap7FirstPickThen("choose-cards/boareskyr-tollkeeper-grant", func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Boareskyr Tollkeeper", game.GrantAbilitiesMod(key))
	})
	effects.Register(effects.Spec{
		OracleID:     "c9f09081-220a-4ee7-a515-6c1422d006a1",
		Name:         "Boareskyr Tollkeeper",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:          key,
			Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
			Text:         "This permanent enters tapped.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Boareskyr Tollkeeper — target opponent reveals all creature and land cards in their hand; choose one; it perpetually gains \"This permanent enters tapped.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.TargetedPlayer(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.Gap8RevealChooseFromHand(ctx, opp, "Boareskyr Tollkeeper — choose a creature or land card", "Boareskyr Tollkeeper",
						func(c game.Card) bool { return c.IsCreature() || c.IsLand() }, then)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
