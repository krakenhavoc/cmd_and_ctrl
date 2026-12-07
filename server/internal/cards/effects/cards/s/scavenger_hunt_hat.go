package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scavenger Hunt — Artifact — Attraction (Unfinity; S82 seam S9-08, GAP9
// batch h016, #6479), the hat, book or scroll, and teeth variant:
//
//	"Visit — Choose "a creature wearing a hat," "a book or scroll," or
//	 "teeth" at random. You have ten seconds to search your library and
//	 reveal a card with the chosen item in its art. If you do, claim the
//	 prize! Then shuffle.
//	 Prize — You get {TK}{TK}, then you may put a sticker on a nonland
//	 permanent you own. Sacrifice Scavenger Hunt and open an Attraction."
//
// The items are read from Scryfall Tagger (owner answer Q15 (b)): "a
// creature wearing a hat" is the hat slug (Tagger tags a hat on whoever
// wears it), "a book or scroll" the book or scroll slug, "teeth" the teeth
// slug. The ten seconds run on the table clock (owner answer Q11 (a),
// S9-09): the sheet and the seat count them down, they stand still while
// the table is paused or a seat is away, and when they run out the search
// has found nothing (CR 701.23b) and the library is still shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d919a53-6ec9-49be-8632-6b53eeabcfd7",
		Name:         "Scavenger Hunt",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ScavengerHuntVisit("Scavenger Hunt", []effects.ScavengerItem{
				{Label: "a creature wearing a hat", AnyOf: [][]string{{"hat"}}},
				{Label: "a book or scroll", AnyOf: [][]string{{"book"}, {"scroll"}}},
				{Label: "teeth", AnyOf: [][]string{{"teeth"}}},
			}),
		},
	})
}
