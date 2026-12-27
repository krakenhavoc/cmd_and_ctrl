package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unearthly Blizzard — Sorcery — Arcane {2}{R} (Champions of Kamigawa, #5603):
// "Up to three target creatures can't block this turn." Blow Your House Down's
// restriction without the Wall clause.
func init() {
	const label = "Unearthly Blizzard — can't block this turn"
	effects.Register(effects.Spec{
		OracleID:     "3066802a-35d0-4e07-99e2-b495398d88b6",
		Name:         "Unearthly Blizzard",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("up to three target creatures").WithCount(0, 3),
		Purpose:      effects.WithEmptyWithoutTargets(effects.ForTargets(effects.CantBlockUntilEOT(0, 0, 0))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBlock, Label: label}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
