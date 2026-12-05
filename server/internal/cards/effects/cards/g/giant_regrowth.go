package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Giant Regrowth — Instant {1}{G}{G} (Alchemy: Streets of New Capenna, S82
// GAP7 f129, #6479):
//
//	"Return target card from your graveyard to your hand. If it's a creature
//	 card, it perpetually gets +3/+3."
//
// The card returns first; if it is a creature card (read off the card, which
// is the same card in the hand) it perpetually gets +3/+3 (S7-04), which it
// keeps in every zone. With the target gone the spell does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ceb575be-c63c-4e2b-8d00-8a7d7c0014e2",
		Name:         "Giant Regrowth",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetCardInGraveyard("target card in your graveyard", effects.YouOwn()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			c, found := ctx.Game.LookupCardForEffect(t.ID)
			if !found {
				return nil
			}
			creature := c.IsCreature()
			if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
				return err
			}
			if !creature {
				return nil
			}
			if z := ctx.Game.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneHand {
				return nil
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(3, 3))
		},
	})
}
