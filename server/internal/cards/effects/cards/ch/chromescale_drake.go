package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chromescale Drake — Creature — Drake {6}{U}{U}{U}, 3/4 (Darksteel, S82 OLD, #5605):
//
//	"Affinity for artifacts (This spell costs {1} less to cast for each artifact
//	 you control.)
//	 Flying
//	 When this creature enters, reveal the top three cards of your library. Put
//	 all artifact cards revealed this way into your hand and the rest into your
//	 graveyard."
//
// Myr Enforcer's affinity, flying printed, and Mulch's reveal: "all" is not a
// choice, so there is no prompt, and the rest are put into the graveyard, not milled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "534eb5bd-1eb0-4a12-8e98-e964495aa7e9",
		Name:              "Chromescale Drake",
		Completeness:      effects.CompletenessFull,
		PrintedKeywords:   []string{"flying"},
		SelfCostModifiers: []game.CostModifier{effects.AffinityFor("Affinity for artifacts", effects.Artifact())},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Chromescale Drake — reveal the top three cards of your library; artifact cards to your hand, the rest to your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Cmdr2B15RevealTopTakeAllMatching(g, item.Controller, item.SourceCardID, 3,
						"Chromescale Drake — reveal the top three cards, artifacts to your hand and the rest to your graveyard", effects.Artifact())
				}),
		},
	})
}
