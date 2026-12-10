package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Twenty Lessons — Sorcery {3} (Unknown Event playtest, S82 GAP9 h027, seam
// S9-15, #6479):
//
//	"Cast a random Lesson spell without paying its mana cost. If that spell
//	 has X in its mana cost, X is 3. (As of today, there are 20 lessons.
//	 Perhaps look up a list and roll a d20?)"
//
// The Lesson is drawn at random from the catalog's cards with the Lesson
// subtype (the owner's answer to Q2; the reminder's "20 lessons" is the
// printed suggestion, the catalog is the pool), put outside the game as a
// card its caster owns, and cast from there during the resolution (CR
// 608.2g) without paying its mana cost. The effect defines X (CR 107.3c), so
// a Lesson with X in its mana cost has X 3 whatever is announced
// (game.CastPermission.XIs). The cast is an instruction, so it can be
// declined only when the Lesson can't be cast; one that isn't cast stays
// outside the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb5d563f-ca42-4315-a4b7-d83482066103",
		Name:         "Twenty Lessons",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.CastRandomCatalogCardFromOutsideForEffect(ctx.Controller(), ctx.Source(), "Twenty Lessons",
				game.CatalogCardFilter{Subtype: "Lesson"}, 3)
			return nil
		},
	})
}
