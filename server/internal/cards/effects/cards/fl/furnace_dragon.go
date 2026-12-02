package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Furnace Dragon — Creature — Dragon {6}{R}{R}{R}, 5/5 (Darksteel, S82 OLD, #5605):
//
//	"Affinity for artifacts (This spell costs {1} less to cast for each artifact
//	 you control.)
//	 Flying
//	 When this creature enters, if you cast it from your hand, exile all artifacts."
//
// Myr Enforcer's affinity, flying printed, and Angel of the Dire Hour's "if you cast it
// from your hand" read off the cast event as the entry trigger is put on the stack
// (CR 603.4 intervening if) and again as it resolves. The exile takes every artifact,
// whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "13d92af9-a6e2-4847-b2e9-179fe0cc840e",
		Name:              "Furnace Dragon",
		Completeness:      effects.CompletenessFull,
		PrintedKeywords:   []string{"flying"},
		SelfCostModifiers: []game.CostModifier{effects.AffinityFor("Affinity for artifacts", effects.Artifact())},
		Purpose:           game.Purpose{Sweep: game.Sweep{Matches: game.SweepArtifacts, How: game.SweepExile}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.B06SelfETB(ev, source, lki, g) && effects.B30CastFromHand(g, source.InstanceID)
			}, "Furnace Dragon — exile all artifacts", func(g *game.Game, item *game.StackItem) error {
				if !effects.B30CastFromHand(g, item.SourceCardID) {
					return nil
				}
				return effects.ExileAllMatching{Match: effects.Artifact()}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
