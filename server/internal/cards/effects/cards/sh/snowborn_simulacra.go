package cardssh

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snowborn Simulacra — Sorcery {X}{U}{U} (Alchemy Horizons: Baldur's Gate;
// S82 GAP8 batch g060, seam S8-34, #6479):
//
//	"Conjure a duplicate of each of X target nontoken permanents into your
//	 hand. Those cards perpetually gain prismatic. If X is 5 or more, you
//	 may put one of them from your hand onto the battlefield."
//
// X target nontoken permanents (TargetsCountedByX); each still legal as the
// spell resolves is duplicated (S7-13) into the caster's hand and the
// duplicates gain prismatic (S8-34). With X of 5 or more the caster may put
// one of THOSE cards (only the duplicates, and only while they are still in
// the hand) onto the battlefield.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7315125-8453-46a5-8d65-e1e29ed72e85",
		Name:         "Snowborn Simulacra",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetsCountedByX(effects.TargetPermanent("X target nontoken permanents", effects.Not(effects.IsTokenPredicate()))),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var of []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					of = append(of, t.ID)
				}
			}
			if len(of) == 0 {
				return nil
			}
			ids, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, of...)
			if err != nil {
				return err
			}
			if err := effects.GainPrismatic(ctx, ids...); err != nil {
				return err
			}
			if ctx.X() < 5 || len(ids) == 0 {
				return nil
			}
			return effects.PutFromHandOntoBattlefield{
				Optional: true,
				Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return slices.Contains(ids, c.InstanceID) },
				Label:    "Snowborn Simulacra — you may put one of the duplicates from your hand onto the battlefield",
			}.Apply(ctx)
		},
	})
}
