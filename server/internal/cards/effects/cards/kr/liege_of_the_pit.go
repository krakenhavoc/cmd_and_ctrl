package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Liege of the Pit — Creature — Demon {5}{B}{B}{B}, 7/7 (Time Spiral, #5596):
//
//	"Flying, trample
//	 At the beginning of your upkeep, sacrifice a creature other than this
//	 creature. If you can't, this creature deals 7 damage to you.
//	 Morph {B}{B}{B}{B}"
//
// Lord of the Pit with a morph cost: the upkeep edict is the shared
// AtYourUpkeepSacrificeAnotherOrSevenDamage. Face down it is a 2/2 with no
// abilities, so it has no upkeep trigger until it is turned face up for
// {B}{B}{B}{B} (CR 702.37).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fd775874-0182-46b1-8624-267bdc4e8075",
		Name:             "Liege of the Pit",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying", "trample"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{B}{B}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeepSacrificeAnotherOrSevenDamage("Liege of the Pit"),
		},
	})
}
