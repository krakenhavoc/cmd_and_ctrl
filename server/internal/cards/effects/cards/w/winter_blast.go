package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Winter Blast — Sorcery {X}{G} (Legends, S82 OLD batch 867, #5639):
//
//	"Tap X target creatures. Winter Blast deals 2 damage to each of those
//	 creatures with flying."
//
// The number of targets is the announced X (Icy Blast's). Flying is read
// through the layers once they are tapped, as the spell resolves; a target
// that is illegal by then is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "594827de-e85f-4aac-b0e6-d92878f0f26c",
		Name:         "Winter Blast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.OldB347XTargetCreatures(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			for _, id := range ids {
				if err := (effects.TapTarget{Target: id}).Apply(ctx); err != nil {
					return err
				}
			}
			return ctx.Game.DamageInstanceForEffect(func() error {
				ctx.Game.RecomputeLayersIfStaleLocked()
				flying := effects.HasKeyword("flying")
				for _, id := range ids {
					c, ok := ctx.Game.LookupCardForEffect(id)
					if !ok || !flying(ctx.Game, ctx.Controller(), c) {
						continue
					}
					if err := (effects.DealDamage{Source: ctx.Source(), Target: id, Amount: 2}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			})
		},
	})
}
