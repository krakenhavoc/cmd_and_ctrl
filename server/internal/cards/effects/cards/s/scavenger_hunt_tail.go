package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scavenger Hunt — Artifact — Attraction (Unfinity; S82 seam S9-08, GAP9
// batch h016, #6479), the elf or goblin, tail, and flying variant:
//
//	"Visit — Choose "an elf or goblin," "a tail," or "a flying creature or
//	 flying vehicle" at random. You have ten seconds to search your library
//	 and reveal a card with the chosen item in its art. If you do, claim
//	 the prize! Then shuffle.
//	 Prize — You get {TK}{TK}, then you may put a sticker on a nonland
//	 permanent you own. Sacrifice Scavenger Hunt and open an Attraction."
//
// The items are read from Scryfall Tagger (owner answer Q15 (b)): "an elf
// or goblin" is the elf or goblin slug, "a tail" the tail slug, and "a
// flying creature or flying vehicle" the flying slug (Tagger's tag for a
// creature or craft in flight). The ten seconds run on the table clock
// (owner answer Q11 (a), S9-09); when they run out the search has found
// nothing (CR 701.23b) and the library is still shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6478d795-fcf1-4d4f-bc2d-bafd9433efbe",
		Name:         "Scavenger Hunt",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ScavengerHuntVisit("Scavenger Hunt", []effects.ScavengerItem{
				{Label: "an elf or goblin", AnyOf: [][]string{{"elf"}, {"goblin"}}},
				{Label: "a tail", AnyOf: [][]string{{"tail"}}},
				{Label: "a flying creature or flying vehicle", AnyOf: [][]string{{"flying"}}},
			}),
		},
	})
}
