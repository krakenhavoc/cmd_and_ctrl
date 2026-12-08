package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// capital offense — instant {2}{B}{B} (Unstable, S82 GAP10 j012, seam S10-11,
// #6479):
//
//	"target creature gets -x/-x until end of turn, where x is the number of
//	 times a capital letter appears in its rules text. (ignore reminder text
//	 and flavor text.)"
//
// x is read as the spell resolves (CR 608.2h) off the target as it then is:
// the capital letters of its rules text, reminder text and mana symbols cut
// (game.RulesTextCapitalLetters, seam S8-12). A card's text is its Oracle
// text through its oracle ID, so a copy has the copied card's; a face-down
// creature and one that lost all its abilities have none. A token that is no
// copy has its printed token card's text (seam S10-11): the printing ADR 0078
// draws it with, or, with none, the text and keywords its catalog template
// prints.
//
// No simplification.
func init() {
	const label = "capital offense — target creature gets -x/-x until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "4eec3b12-7177-45cd-af3f-6bdca657d274",
		Name:         "capital offense",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{Answers: game.AnswerRemove,
			Targets: game.ForTargets(effects.HarmUntilEOT(0, 0, 0))},
		Targets: effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			var x int
			ctx.Game.RecomputeLayersIfStaleLocked()
			if c, found := ctx.Game.LookupCardForEffect(id); found {
				x = game.RulesTextCapitalLetters(c)
			}
			if x == 0 {
				return nil
			}
			return effects.BoostUntilEOT{Target: id, Power: -x, Toughness: -x, Label: label}.Apply(ctx)
		},
	})
}
