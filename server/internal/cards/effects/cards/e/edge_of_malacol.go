package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Edge of Malacol — Plane — Belenon (Planechase Anthology, S82 gap7, #6479):
//
//	"If a creature you control would untap during your untap step, put two
//	 +1/+1 counters on it instead.
//	 Whenever chaos ensues, untap each creature you control."
//
// A plane (ADR 0216 §6). The static is a replacement of the untap step's
// untapping (CR 502.3, CR 614.1a): each tapped creature the planar controller
// controls stays tapped and gets two +1/+1 counters, the way Freyalise's Winds
// swaps the untap for removing counters (game.UntapStepRestriction.AddsCounter),
// read from the command zone while the plane is face up (CR 901.7). A creature
// that is already untapped would not untap and gets nothing. The chaos ability
// (CR 311.7) is a plain untap, which the replacement does not touch (it is not
// the untap step).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb467901-a68d-4922-8ceb-867b582c8fe7",
		Name:         "Edge of Malacol",
		Completeness: effects.CompletenessFull,
		UntapStepRestrictions: []game.UntapStepRestriction{{
			Label:        "Edge of Malacol — a creature you control that would untap gets two +1/+1 counters instead",
			AddsCounter:  game.CounterPlusOne,
			AddsCounterN: 2,
			Restricts: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target != nil && source != nil && target.IsCreature() && target.Controller == source.Controller
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Edge of Malacol — untap each creature you control", untapEachCreatureYouControl),
		},
	})
}

func untapEachCreatureYouControl(g *game.Game, item *game.StackItem) error {
	return effects.B16UntapAllYouControlMatching(effects.NewContext(g, item), item.Controller, game.Card.IsCreature)
}
