package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aggressive Crag — Land (Mystery Booster 2 playtest, S82 gap7 f037, #6479):
//
//	"At the beginning of your combat step, tap Aggressive Crag.
//	 {T}: Add {R} or {W}."
//
// A land with one mana ability and a trigger at the beginning of its
// controller's combat that taps it (so its mana is for the first main phase).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02bd033c-684f-420d-b8d0-5e7ebf161af3",
		Name:         "Aggressive Crag",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Aggressive Crag — tap Aggressive Crag", effects.OldB395TapThis),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{R|W}",
			Label:    "Add {R} or {W}",
		}},
	})
}
