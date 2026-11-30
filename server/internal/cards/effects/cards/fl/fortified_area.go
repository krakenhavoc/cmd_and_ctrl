package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fortified Area — Enchantment {1}{W}{W} (Legends, S82 OLD batch 872):
//
//	"Wall creatures you control get +1/+0 and have banding. (Any creatures with
//	 banding, and up to one without, can attack in a band. Bands are blocked as a
//	 group. If any creatures with banding you control are blocking or being blocked
//	 by a creature, you divide that creature's combat damage, not its controller,
//	 among any of the creatures it's being blocked by or is blocking.)"
//
// The shared tribal lord for the pump and the keyword grant, over your Walls
// (the enchantment itself is no creature).
//
// No simplification.
func init() {
	f := effects.TribeFilter{Tribes: []string{"Wall"}, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "cef37acf-ee97-48bf-a605-b17efcce5ce8",
		Name:         "Fortified Area",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(f, 1, 0),
			effects.TribalKeywordGrant(f, "banding"),
		},
	})
}
