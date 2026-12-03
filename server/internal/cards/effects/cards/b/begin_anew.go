package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Begin Anew — Sorcery {G}{G}{W}{W} (Alchemy: Innistrad: Midnight Hunt, S82
// GAP7 f125, #6479):
//
//	"Destroy all creatures. Creature cards in your hand perpetually get +1/+1."
//
// The sweep is one simultaneous destruction (CR 701.8, DestroyAllMatching).
// Then every creature card in the controller's hand, read as the second
// sentence is carried out, perpetually gets +1/+1 (S7-04). Destroyed creatures
// go to graveyards, not to a hand, so the order of the two sentences cannot
// change which cards are in the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ced2aa2-f102-4192-bb40-685b8f175c97",
		Name:         "Begin Anew",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DestroyAllMatching{Match: effects.Creature()}).Apply(ctx); err != nil {
				return err
			}
			return effects.Gap7F125CreatureCardsInHandGrow(ctx, 1, 1)
		},
	})
}
