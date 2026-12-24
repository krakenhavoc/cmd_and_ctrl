package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Martyr's Cry — Sorcery {W}{W} (The Dark, S82 OLD b863, #5638):
//
//	"Exile all white creatures. For each creature exiled this way, its
//	 controller draws a card."
//
// Bane of Progress's mass verb with a keyed tail: every white creature on the
// battlefield (the caster's own included) is exiled at once, and the tail is
// told the pre-move copies of those that really reached exile, so each one's
// last controller (CR 608.2h) draws a card for it, in turn order. A commander
// that went to the command zone instead (CR 903.9) is not counted. "White" is
// a word of the card's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b636f17d-b54a-4a72-9a5e-ce13e7b4f00a",
		Name:         "Martyr's Cry",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile, Partial: true,
			Returns: game.SweepReturn{Draws: 1}}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			white := ctx.TextColor("W")
			return effects.ExileAllMatching{
				Match:    effects.And(effects.Creature(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasColor(white) }),
				ThenTail: ctx.ItemTail(effects.S82OldB863MartyrsCryDraws),
			}.Apply(ctx)
		},
	})
}
