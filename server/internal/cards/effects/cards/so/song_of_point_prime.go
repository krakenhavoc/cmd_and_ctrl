package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Song of Point Prime — Sorcery {1}{B} (Alchemy: Edge of Eternities, S82
// GAP8 g050, seam S8-30, #6479):
//
//	"Each opponent sacrifices a creature of their choice.
//	 Conjure a card named Cantor of the Refrain into your graveyard."
//
// Each opponent chooses and sacrifices their own creature, then the caster
// conjures Cantor of the Refrain (a catalog card, cantor_of_the_refrain.go)
// into their graveyard, where its warp-cast trigger works.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "808ad690-202a-4adf-b38a-499e144f8c06",
		Name:         "Song of Point Prime",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			effects.EachPlayerSacrifices{ExceptController: true, Match: effects.Creature(), Label: "a creature"},
			effects.CheckConjure("Song of Point Prime", effects.Conjure{Names: []string{"Cantor of the Refrain"}, Zone: game.ZoneGraveyard}),
		),
	})
}
