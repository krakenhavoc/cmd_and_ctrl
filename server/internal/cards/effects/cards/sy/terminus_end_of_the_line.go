package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Terminus, End of the Line — Plane — Atlanta (Black Lotus Unknown Planechase,
// S82 seam S8-09, #6479):
//
//	"When you planeswalk here, each player puts all creatures they control
//	 on the bottom of their deck in a random order.
//	 Each card in your hand has miracle. Its miracle cost is equal to its
//	 mana cost minus {4}. (You may cast a card for its miracle cost when you
//	 draw it if it's the first card you drew this turn.)"
//
// A plane (ADR 0216 §6). The static is Aminatou, Veil Piercer's granted
// miracle (CR 702.94a) with no card filter, read from the command zone
// (CR 901.7): the planar controller's first draw each turn may be revealed,
// and the card cast for its own mana cost less {4} generic, coloured symbols
// kept and never below {0} (CR 118.7a). A land has no miracle offer (it is
// played, not cast, CR 305.1). The reveal trigger is the plane's (S8-09: a face-up
// plane is a granted miracle's source), so it ends when the plane leaves.
// The planeswalk ability puts each player's creatures, in turn order, on the
// bottom of their owners' libraries in a random order; a commander's owner
// is asked first (CR 903.9).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "3d6eaa1e-8119-4576-a785-55216d9d127e",
		Name:                    "Terminus, End of the Line",
		Completeness:            effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.MiracleForEachCardInYourHandReducedBy(4)},
		Triggered: []game.TriggeredAbility{
			// #8148: the tuck is declared as an exile sweep. Neither
			// indestructible nor regeneration keeps a creature from the
			// bottom of its library, and nothing comes back, so a held
			// phase-out or sacrifice outlet answers it and survive does not.
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkToThis("Terminus, End of the Line — each player puts all creatures they control on the bottom of their deck in a random order",
				effects.PutEachPlayersCreaturesOnTheBottomInRandomOrder),
				game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}),
		},
	})
}
