package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sheoldred's Terror — Instant {B} (Unknown Event, S82 gap8 g003, #6479):
//
//	"Destroy target creature not originally printed in an Argentum expansion.
//	 (Mirrodin, Darksteel, Fifth Dawn, Scars of Mirrodin, Mirrodin Besieged,
//	 New Phyrexia, and Phyrexia: All Will Be One are Argentum expansions. ...)"
//
// "Originally printed in" is the card's earliest printing (PrintedFacts.
// OriginalSet), as Crux of Mirrodin reads it; a token or a card with no known
// history was not originally printed in any expansion, so it is a legal target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b0a4bbfe-cb61-4624-ac83-b50bae352d10",
		Name:         "Sheoldred's Terror",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.TargetCreature("target creature not originally printed in an Argentum expansion",
			effects.Not(effects.OriginallyPrintedIn("mrd", "dst", "5dn", "som", "mbs", "nph", "one"))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
						return err
					}
				}
			}
			return nil
		},
	})
}
