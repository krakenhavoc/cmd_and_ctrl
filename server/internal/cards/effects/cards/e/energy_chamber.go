package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Energy Chamber — Artifact {2} (Duel Decks: Elspeth vs. Tezzeret, S82 OLD gap
// batch c019, #5578):
//
//	"At the beginning of your upkeep, choose one —
//	 • Put a +1/+1 counter on target artifact creature.
//	 • Put a charge counter on target noncreature artifact."
//
// Bejeweled Warg's modal trigger, with a target on each bullet: the mode is
// chosen as the trigger goes on the stack (CR 700.2), then its target, which
// is re-checked at resolution (CR 608.2b). A bullet with no legal target can't
// be chosen (CR 700.2b). A noncreature artifact may be the Chamber itself.
//
// No simplification.
func init() {
	const name = "Energy Chamber"
	upkeep := effects.AtYourUpkeep(name+" — choose one", func(*game.Game, *game.StackItem) error { return nil })
	upkeep.Modes = effects.ChooseOne(
		effects.ModeDoing("Put a +1/+1 counter on target artifact creature.",
			effects.TargetCreature("target artifact creature", effects.Artifact()),
			effects.PlusOneCounterOnTheModesTarget),
		effects.ModeDoing("Put a charge counter on target noncreature artifact.",
			effects.TargetPermanent("target noncreature artifact", effects.Artifact(), effects.Not(effects.Creature())),
			effects.CounterOnTheModesTarget("charge")),
	)
	effects.Register(effects.Spec{
		OracleID:     "c0880a44-27d5-4e21-915c-678ee46fa3d9",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{upkeep},
	})
}
