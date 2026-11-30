package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Magnetic Mountain — Enchantment {1}{R}{R} (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"Blue creatures don't untap during their controllers' untap steps.
//	 At the beginning of each player's upkeep, that player may choose any number of tapped blue
//	 creatures they control and pay {4} for each creature chosen this way. If the player does,
//	 untap those creatures."
//
// The first line is an untap-step restriction (CR 502.3) over every blue creature, whoever controls
// it. The upkeep line asks the player whose upkeep it is, as the trigger resolves, which of their
// tapped blue creatures to untap, then charges {4} for each as one payment (Mudslide's shape).
//
// No simplification.
func init() {
	blue := effects.And(effects.Creature(), effects.OfColor("U"))
	effects.Register(effects.Spec{
		OracleID:              "5c28fc22-7da6-4f15-b02b-6ff10981466c",
		Name:                  "Magnetic Mountain",
		Completeness:          effects.CompletenessFull,
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringTheirControllersUntapSteps(blue)},
		Triggered: []game.TriggeredAbility{
			magneticMountainUntap.Trigger("Magnetic Mountain — that player may choose any number of tapped blue creatures they control and pay {4} for each; if they do, untap those creatures"),
		},
	})
}

var magneticMountainUntap = effects.NewS82OldB893UntapPerCreature("magnetic-mountain", "Magnetic Mountain", "{4}",
	effects.And(effects.Creature(), effects.OfColor("U")))
