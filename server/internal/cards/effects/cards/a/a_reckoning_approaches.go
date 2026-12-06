package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Reckoning Approaches — Scheme (Archenemy: Nicol Bolas, GAP7 batch f222,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, look at the top six cards of your
//	 library. You may put a creature card from among them onto the battlefield.
//	 Put the rest on the bottom of your library in any order."
//
// Summoning Trap's look: one optional creature card from the six enters, the
// rest go to the bottom in an order the archenemy chooses.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f8174641-3514-4811-9eb4-f0dc89ad79e1",
		Name:         "A Reckoning Approaches",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("A Reckoning Approaches — look at the top six cards; you may put a creature card onto the battlefield; the rest on the bottom in any order",
				func(g *game.Game, item *game.StackItem) error {
					player := item.Controller
					return effects.PutFromLibraryOntoBattlefield{
						Player:   player,
						Cards:    g.LookAtTopOfLibraryForEffect(player, 6),
						Match:    effects.Creature(),
						Max:      1,
						Optional: true,
						Label:    "A Reckoning Approaches — you may put a creature card from among them onto the battlefield",
						ThenTail: effects.BnsB06PutRestOnBottomInAnyOrder,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
