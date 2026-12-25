package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Western Cloud — Plane — Gobakhan (March of the Machine Commander,
// S82 gap7 f004, #6479):
//
//	"Prevent all damage that would be dealt to creatures and planeswalkers
//	 you control.
//	 Whenever chaos ensues, create three tapped Treasure tokens. They each
//	 deal 1 damage to each creature and each planeswalker."
//
// A plane (ADR 0216 §6). The static is a prevention effect (CR 615) read
// from the command zone while the plane is face up (CR 901.7), over the
// planar controller's creatures and planeswalkers, from any source. The
// chaos ability (CR 311.7) creates the Treasures, then each Treasure deals
// 1 damage to every creature and planeswalker, the planar controller's
// included (which the static then prevents).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4abae901-eb47-4318-bf64-322a893c2833",
		Name:         "The Western Cloud",
		Completeness: effects.CompletenessFull,
		// The chaos ability is a sweep: three 1-damage sources over every
		// creature (ADR 0126 §4).
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}},
		Replacements: []game.ReplacementEffect{
			effects.F004PreventDamageToCreaturesAndPlaneswalkersYouControl("The Western Cloud — prevent all damage that would be dealt to creatures and planeswalkers you control"),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WheneverChaosEnsues("The Western Cloud — create three tapped Treasure tokens; they each deal 1 damage to each creature and each planeswalker",
				effects.F004WesternCloudChaos), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}),
		},
	})
}
