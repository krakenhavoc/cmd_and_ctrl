package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crux of Mirrodin — Sorcery {3}{W}{W} (Unknown Event, S82 gap7 f164, #6479):
//
//	"Choose one —
//	 • Destroy all nonland permanent cards originally printed in the Mirrodin,
//	   Darksteel, Fifth Dawn, and Scars of Mirrodin expansions.
//	 • Destroy all nonland permanent cards originally printed in the Mirrodin
//	   Besieged, New Phyrexia, and Phyrexia: All Will Be One expansions."
//
// "Originally printed in" is the card's earliest printing among all of its
// printings (game.PrintedFacts.OriginalSet), not the printing the deck chose; a
// token or a card with no known history is in neither list. Each mode is one
// simultaneous destruction of the nonland permanents on the battlefield.
//
// No simplification.
func init() {
	sweep := func(label string, codes ...string) game.ModeOption {
		return effects.ModeDoing(label, nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.DestroyAllMatching{Match: effects.And(effects.Nonland(), effects.OriginallyPrintedIn(codes...))}.Apply(ctx)
		})
	}
	effects.Register(effects.Spec{
		OracleID:     "e8446c97-6760-452f-9bdd-53fdd1fdf391",
		Name:         "Crux of Mirrodin",
		Completeness: effects.CompletenessFull,
		// Only the permanents first printed in the named expansions are destroyed.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepDestroy, Partial: true}},
		Modes: effects.ChooseOne(
			sweep("Destroy all nonland permanent cards originally printed in the Mirrodin, Darksteel, Fifth Dawn, and Scars of Mirrodin expansions.", "mrd", "dst", "5dn", "som"),
			sweep("Destroy all nonland permanent cards originally printed in the Mirrodin Besieged, New Phyrexia, and Phyrexia: All Will Be One expansions.", "mbs", "nph", "one"),
		),
	})
}
