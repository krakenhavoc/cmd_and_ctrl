package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Camel — Creature — Camel {W}, 0/1 (Arabian Nights, S82 OLD batch 892, #5641):
//
//	"Banding (Any creatures with banding, and up to one without, can attack in a
//	 band. Bands are blocked as a group. If any creatures with banding you
//	 control are blocking or being blocked by a creature, you divide that
//	 creature's combat damage, not its controller, among any of the creatures
//	 it's being blocked by or is blocking.)
//	 As long as this creature is attacking, prevent all damage Deserts would deal
//	 to this creature and to creatures banded with this creature."
//
// Banding is the engine's (CR 702.22). The prevention is a standing CR 615
// effect that applies only while the Camel is attacking, to damage from a Desert
// dealt to the Camel or to another creature of its band
// (OldB892PreventDamageFromDesertsToItAndItsBand).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d33b3591-c01f-4ac4-8626-7cbfdabaf90d",
		Name:            "Camel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordBanding},
		Replacements: []game.ReplacementEffect{
			effects.OldB892PreventDamageFromDesertsToItAndItsBand("Camel — while it's attacking, prevent all damage Deserts would deal to it and to creatures banded with it"),
		},
	})
}
