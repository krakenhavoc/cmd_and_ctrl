package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Llawan, Cephalid Empress — Legendary Creature — Octopus Noble {3}{U}, 2/3 (Secret
// Lair Drop):
//
//	"When Llawan enters, return all blue creatures your opponents control to their
//	 owners' hands.
//	 Your opponents can't cast blue creature spells."
//
// The enters trigger is a mass bounce (BounceAllMatching) over the blue creatures
// the controller's opponents control as it resolves, one simultaneous event, the
// colour read through the layers. The second ability is a cast restriction on
// every player but Llawan's controller (OpponentsCantCast): it covers blue
// creature spells only, judged on the spell's own colour and type, and lasts while
// Llawan is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55f9a9a2-2842-4555-8b54-03aebc8d6fb8",
		Name:         "Llawan, Cephalid Empress",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepBounce, OpponentsOnly: true, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Llawan, Cephalid Empress — return all blue creatures your opponents control to their owners' hands",
				effects.Do(effects.BounceAllMatching{Match: effects.And(effects.Creature(), effects.OfColor("U"), effects.OpponentControls())})),
		},
		CastRestrictions: []game.CastRestriction{
			effects.OpponentsCantCast("Your opponents can't cast blue creature spells.", effects.And(effects.Creature(), effects.OfColor("U"))),
		},
	})
}
