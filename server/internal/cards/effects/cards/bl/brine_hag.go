package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brine Hag — Creature — Hag {2}{U}{U}, 2/2 (Legends, S82 OLD batch 882, #5639):
//
//	"When this creature dies, the base power and toughness of each creature
//	 that dealt damage to it this turn become 0/2. (This effect lasts
//	 indefinitely.)"
//
// The creatures are those the turn's damage record names as dealers to the Hag
// that has just died (combat and noncombat damage both, prevented damage never,
// CR 400.7), fixed as the trigger resolves (CR 611.2c). Each that is still the
// same creature on the battlefield gets a base-power-and-toughness effect with
// no end (CR 611.2a, layer 7b), so later pumps and counters still apply.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0165326-f1a6-4fc0-94c1-4b33f24d36f5",
		Name:         "Brine Hag",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Brine Hag — the base power and toughness of each creature that dealt damage to it this turn become 0/2",
				effects.OldB882BrineHagDies),
		},
	})
}
