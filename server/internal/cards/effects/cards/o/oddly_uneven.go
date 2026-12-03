package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oddly Uneven — Sorcery {3}{W}{W} (Unstable, #6479 f157):
//
//	"Choose one —
//	 • Destroy each creature with an odd number of words in its name.
//	   (Hyphenated words are one word.)
//	 • Destroy each creature with an even number of words in its name."
//
// A modal sweep: the mode is chosen as the spell is cast, the creatures are
// those on the battlefield as it resolves (CR 611.2c), and the count reads
// each creature's name as the layers give it, so a name sticker or a copy
// counts. A hyphenated word is one word and a comma stays with its word.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef2ca5fc-aadb-4490-98b0-fa34d9554c27",
		Name:         "Oddly Uneven",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		Modes: effects.ChooseOne(
			effects.Mode("Destroy each creature with an odd number of words in its name."),
			effects.Mode("Destroy each creature with an even number of words in its name."),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			odd := ctx.HasMode(0)
			return effects.DestroyAllMatching{Match: effects.And(effects.Creature(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				return (effects.F157WordsInPermanentName(c)%2 == 1) == odd
			})}.Apply(ctx)
		},
	})
}
