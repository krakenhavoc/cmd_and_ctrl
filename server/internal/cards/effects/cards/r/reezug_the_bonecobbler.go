package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reezug, the Bonecobbler — Legendary Creature — Spirit Artificer {1}{B},
// 1/3 (Alchemy: Dominaria United, S82 GAP7 f120, #6479):
//
//	"{T}: Target creature card in your graveyard perpetually becomes an
//	 artifact. You may cast that card this turn. (It loses all other card
//	 types.)"
//
// The card becomes only an artifact for good (S7-04, every other card type it
// has is removed), so it is cast as an artifact spell with its printed cost,
// from your graveyard, this turn. The permission is for that object only, so a
// card that has left the graveyard is not offered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d13b0316-5bc9-454b-b84f-42eae605da2e",
		Name:         "Reezug, the Bonecobbler",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature card in your graveyard perpetually becomes an artifact. You may cast that card this turn.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCardInGraveyard("target creature card in your graveyard", effects.Creature(), effects.YouOwn()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					return nil
				}
				if err := effects.Gap7PerpetuallyBecomesOnly(ctx, t.ID, "Artifact"); err != nil {
					return err
				}
				c, ok := g.LookupCardForEffect(t.ID)
				if !ok {
					return nil
				}
				g.GrantCastPermissionForEffect(game.CastPermission{
					Player:   item.Controller,
					Zone:     game.ZoneGraveyard,
					Cards:    []game.PermissionCardRef{{ID: t.ID, Epoch: c.ObjectEpoch}},
					Source:   ctx.Source(),
					Label:    "Reezug, the Bonecobbler — you may cast that card this turn",
					Duration: g.UntilEndOfTurnDuration(),
				})
				return nil
			},
		}},
	})
}
