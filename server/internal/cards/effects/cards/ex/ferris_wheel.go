package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ferris Wheel — Artifact — Attraction (Unfinity, S82 GAP9 h009, seam
// S9-03, #6479):
//
//	"Visit — Choose target creature that hasn't been phased out with this
//	 Attraction. That creature phases out until you roll a 3 or less while
//	 rolling to visit your Attractions."
//
// A visit ability (CR 702.159a) on the printing's lights (Card.
// AttractionLights). Its target is any creature that this Attraction, as
// the object it is now, has never phased out as the object that creature
// is now (game.TargetSpec.NotPhasedOutWithSource, read off the game's log;
// CR 400.7). The creature phases out (CR 702.26, with everything attached
// to it) off the untap step's clock, and phases in as soon as the visit's
// controller rolls a result of 3 or less while rolling to visit their
// Attractions (game/dice_visit_phase.go), before that roll's visits.
//
// No simplification.
func init() {
	target := effects.TargetCreature("target creature that hasn't been phased out with this Attraction")
	target.NotPhasedOutWithSource = true
	effects.Register(effects.Spec{
		OracleID:     "9a41a4ad-944f-4326-b53b-1176f98bcce4",
		Name:         "Ferris Wheel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Ferris Wheel", func(g *game.Game, item *game.StackItem) error {
				ts := effects.NewContext(g, item).LegalTargets()
				if len(ts) == 0 || ts[0].Kind != game.TargetCard {
					return nil
				}
				g.PhaseOutUntilVisitRollForEffect(game.ObjectRef{ID: item.SourceCardID, Epoch: item.SourceEpoch}, item.Controller, 3, ts[0].ID)
				return nil
			}), target),
		},
	})
}
