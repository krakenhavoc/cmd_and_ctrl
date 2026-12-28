package cardsg

import (
	"github.com/google/uuid"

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
			if !c.IsCreature() {
				return effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
			}
			return effects.ReturnToHandThen(ctx.Game, []uuid.UUID{t.ID}, ctx.ItemTail(giantRegrowthReturned))
		},
	})
}

// giantRegrowthReturned is the perpetual +3/+3, for a creature card that
// reached a hand. An on-disk key: never renamed, never reused.
var giantRegrowthReturned = effects.CardTail("giant-regrowth/returned", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.PerpetuallyModifyCard(ctx, o.IDs[0], game.ModifyPTMod(3, 3))
})
