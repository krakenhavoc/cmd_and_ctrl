package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spitting Slug — Creature — Slug {1}{G}{G}, 2/4 (The Dark, S82 OLD b861,
// #5638):
//
//	"Whenever this creature blocks or becomes blocked, you may pay {1}{G}. If
//	 you do, this creature gains first strike until end of turn. Otherwise, each
//	 creature blocking or blocked by this creature gains first strike until end
//	 of turn."
//
// Bushido's blocks-or-becomes-blocked trigger asking a keyed may-pay: the paid
// branch gives the Slug first strike, the declined one (and a payment the
// controller can't make) gives it to each creature blocking it or blocked by
// it, read as the ability resolves (CR 611.2c). Both are until the cleanup
// step (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77af5e31-ac4d-4112-9138-e12abb5ce144",
		Name:         "Spitting Slug",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventBlock, game.EventBecomesBlocked}, effects.ThisBlocksOrBecomesBlocked,
				"Spitting Slug — you may pay {1}{G}: it gains first strike, otherwise each creature blocking or blocked by it does",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}{G}",
						Question: "Spitting Slug — pay {1}{G}? If you do, it gains first strike; otherwise each creature blocking or blocked by it does.",
						Then:     spittingSlugPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// spittingSlugPaid is the keyed answer: paid, the Slug gains first strike;
// not paid ("Otherwise"), each creature blocking or blocked by it does. An
// on-disk key: never renamed, never reused.
var spittingSlugPaid = effects.PayUnlessBranches("pay-unless/spitting-slug-first-strike",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if !effects.OnBattlefield(ctx.Game, ctx.Source()) {
			return nil
		}
		return effects.GrantKeywordUntilEOT{Target: ctx.Source(), Keywords: []string{"first strike"}, Label: "Spitting Slug — first strike"}.Apply(ctx)
	},
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		slug, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		if !ok || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.InstanceID == slug.InstanceID {
				continue
			}
			if slug.IsBlockingAttacker(c.InstanceID) || c.IsBlockingAttacker(slug.InstanceID) {
				ids = append(ids, c.InstanceID)
			}
		}
		for _, id := range ids {
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"first strike"}, Label: "Spitting Slug — first strike"}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
