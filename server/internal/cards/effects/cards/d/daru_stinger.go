package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daru Stinger — Creature — Soldier {3}{W}, 1/1 (Legions, S82 gap batch d032,
// #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Soldier card you reveal in your hand.)
//	 {T}: This creature deals damage equal to the number of +1/+1 counters on it
//	 to target attacking or blocking creature."
//
// Kilnmouth Dragon's amplify and damage, aimed at an attacking or blocking
// creature (CR 506.4): the count is read as the ability resolves from the
// Stinger as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "696bff10-4e46-48a7-b2af-13387b9d9da0",
		Name:         "Daru Stinger",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Daru Stinger", 1, "Soldier")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals damage equal to the number of +1/+1 counters on it to target attacking or blocking creature.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target attacking or blocking creature", effects.And(effects.Creature(), effects.AttackingOrBlocking())),
			Effect:  effects.SourceCountersDamageToTarget,
		}},
	})
}
