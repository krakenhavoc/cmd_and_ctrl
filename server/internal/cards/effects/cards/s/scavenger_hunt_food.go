package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scavenger Hunt — Artifact — Attraction (Unfinity; S82 seam S9-08, GAP9
// batch h016, #6479), the humanoid animal or alien, food, and horns and
// tusks variant:
//
//	"Visit — Choose "a humanoid animal or alien," "food," or "horns and
//	 tusks" at random. You have ten seconds to search your library and
//	 reveal a card with the chosen item in its art. If you do, claim the
//	 prize! Then shuffle.
//	 Prize — You get {TK}{TK}, then you may put a sticker on a nonland
//	 permanent you own. Sacrifice Scavenger Hunt and open an Attraction."
//
// The items are read from Scryfall Tagger (owner answer Q15 (b)): "a
// humanoid animal or alien" is the humanoid-animal or alien slug, "food"
// the food slug, and "horns and tusks" an artwork tagged with both horns
// and tusks (the card writes "or" where either will do, as in its first
// item). The ten seconds run on the table clock (owner answer Q11 (a),
// S9-09); when they run out the search has found nothing (CR 701.23b) and
// the library is still shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05b9c160-e160-455e-8939-6096fae31769",
		Name:         "Scavenger Hunt",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ScavengerHuntVisit("Scavenger Hunt", []effects.ScavengerItem{
				{Label: "a humanoid animal or alien", AnyOf: [][]string{{"humanoid-animal"}, {"alien"}}},
				{Label: "food", AnyOf: [][]string{{"food"}}},
				{Label: "horns and tusks", AnyOf: [][]string{{"horns", "tusks"}}},
			}),
		},
	})
}
