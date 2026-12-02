package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Maelstrom Djinn — Creature — Djinn {7}{U}, 5/6 (Future Sight, #5594):
//
//	"Flying
//	 Morph {2}{U}
//	 When this creature is turned face up, put two time counters on it and it
//	 gains vanishing."
//
// The trigger puts the counters on it and grants the vanishing upkeep and
// last-counter triggers (CR 702.63a) as an indefinite grant pinned to this
// permanent (Balduvian Shaman's cumulative upkeep). The entry counters are not
// part of the gain: this effect puts the two counters itself.
//
// No simplification.
const maelstromDjinnGrant = "maelstrom-djinn/vanishing"

func init() {
	effects.Register(effects.Spec{
		OracleID:         "351988f0-59c6-492d-8a39-efa0329e1447",
		Name:             "Maelstrom Djinn",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
		Grants: []effects.AbilityGrant{{
			Key:       maelstromDjinnGrant,
			Triggered: effects.Cmdr2B17VanishingTriggers(),
			Text:      "Vanishing",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Maelstrom Djinn — put two time counters on it; it gains vanishing", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				if err := (effects.CounterOnThis{Kind: game.CounterTime, N: 2}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantAbilitiesFor{
					Target:   item.SourceCardID,
					Keys:     []string{maelstromDjinnGrant},
					Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
					Label:    "Maelstrom Djinn — gains vanishing",
				}.Apply(ctx)
			}),
		},
	})
}
