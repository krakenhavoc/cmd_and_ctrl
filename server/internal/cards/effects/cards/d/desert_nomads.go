package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Desert Nomads — Creature — Human Nomad {2}{R}, 2/2 (Arabian Nights, S82 OLD
// batch 892, #5641):
//
//	"Desertwalk
//	 Prevent all damage that would be dealt to this creature by Deserts."
//
// Desertwalk is the engine's (CR 702.14). The prevention is a standing CR 615
// effect (OldB892PreventDamageFromDeserts): damage from a Desert source, combat
// or not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3247fca3-7458-47ee-875b-c55f2a3e2962",
		Name:            "Desert Nomads",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"desertwalk"},
		Replacements: []game.ReplacementEffect{
			effects.OldB892PreventDamageFromDeserts("Desert Nomads — prevent all damage that would be dealt to it by Deserts"),
		},
	})
}
