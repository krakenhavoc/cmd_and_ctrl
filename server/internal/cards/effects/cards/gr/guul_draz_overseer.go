package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guul Draz Overseer — Creature — Vampire {4}{B}{B}, 3/4 (Battle for
// Zendikar):
//
//	"Flying
//	 Landfall — Whenever a land you control enters, other creatures you
//	 control get +1/+0 until end of turn. If that land is a Swamp, those
//	 creatures get +2/+0 until end of turn instead."
//
// The creatures you control as the ability resolves are the ones pumped
// (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9eff1ce5-41e4-4ae6-9480-2b549c8546bd",
		Name:            "Guul Draz Overseer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Landfall("Guul Draz Overseer — other creatures you control get +1/+0 until end of turn, +2/+0 if that land is a Swamp",
				// #8724: declared, so the order prompt can compare it.
				effects.Do(effects.IfElse{
					Cond: effects.EnteredHasSubtype{Subtype: "Swamp"},
					Then: []effects.Applier{effects.PumpEachCreatureYouControl{Power: 2, Others: true, Label: "Guul Draz Overseer — other creatures get +P/+0"}},
					Else: []effects.Applier{effects.PumpEachCreatureYouControl{Power: 1, Others: true, Label: "Guul Draz Overseer — other creatures get +P/+0"}},
				})),
		},
	})
}
