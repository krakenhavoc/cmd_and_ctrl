package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liquify — Instant {2}{U} (Torment, S82 gap d004, #5612):
//
//	"Counter target spell with mana value 3 or less. If that spell is countered
//	 this way, exile it instead of putting it into its owner's graveyard."
//
// Spell Snare's clause at "3 or less" (an {X} counts at its chosen value, CR
// 202.3e), with Spell Shrivel's countering into exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc9ae094-139f-4f28-9d4e-4d6def765744",
		Name:         "Liquify",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell with mana value 3 or less", effects.ManaValueLE(3)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				return effects.CounterTarget{StackID: t.ID, Dest: game.ZoneRef{Kind: game.ZoneExile}}.Apply(ctx)
			}
			return nil
		},
	})
}
