package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kobold Drill Sergeant — Creature — Kobold Soldier {1}{R}, 1/2 (Legends, S82 OLD batch 872):
//
//	"Other Kobold creatures you control get +0/+1 and have trample."
//
// The shared tribal lord for the pump (layer 7c) and the keyword grant (layer 6),
// both over your other Kobolds.
//
// No simplification.
func init() {
	f := effects.TribeFilter{Tribes: []string{"Kobold"}, Others: true, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "a6409aa6-035c-4859-8135-90d34d67f72c",
		Name:         "Kobold Drill Sergeant",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(f, 0, 1),
			effects.TribalKeywordGrant(f, "trample"),
		},
	})
}
