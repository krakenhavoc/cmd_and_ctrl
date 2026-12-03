package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Norn's Seedcore — Plane — New Phyrexia (March of the Machine Commander, S82
// gap7 f002, #6479):
//
//	"When you planeswalk to Norn's Seedcore, chaos ensues.
//	 Whenever chaos ensues, reveal cards from the top of your planar deck
//	 until you reveal a plane card. Planeswalk to it, except don't
//	 planeswalk away from any plane. Put the rest of the revealed cards on
//	 the bottom of your planar deck in any order."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first ability is "chaos ensues" as an effect (CR 311.7): every face-up
// plane's chaos ability triggers, this one's included. The chaos ability is
// game.PlaneswalkToRevealedPlaneForEffect: the revealed plane is turned face
// up beside every face-up card (so more than one plane is face up, and a
// later planeswalk walks away from all of them, CR 901.11c), its "when you
// planeswalk to" abilities trigger (CR 701.31d), and the revealed phenomena
// go to the bottom in the order the player picks. The instruction turns up
// the revealed card, not the top card, so it is not the top-card planeswalk
// CR 701.31b describes and a replacement that reorders the top of the deck
// before one (Susan Foreman) has nothing to apply to.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab72ff80-738a-4468-aecf-5d806143f791",
		Name:         "Norn's Seedcore",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Norn's Seedcore — chaos ensues", func(g *game.Game, item *game.StackItem) error {
				g.ChaosEnsuesForEffect(item.Controller, item.SourceCardID)
				return nil
			}),
			effects.WheneverChaosEnsues("Norn's Seedcore — reveal until a plane card and planeswalk to it without planeswalking away; the rest go to the bottom",
				func(g *game.Game, item *game.StackItem) error {
					return g.PlaneswalkToRevealedPlaneForEffect(item.Controller)
				}),
		},
	})
}
