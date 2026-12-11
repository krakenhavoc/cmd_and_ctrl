package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Very Cryptic Command — Instant {1}{U}{U}{U} (Unstable, the 49b printing, S82
// gap7 f169, #6479, oracle 48d94218-a460-4974-82b9-d3a9cba9998e):
//
//	"Choose two —
//	 • Untap two target permanents.
//	 • Tap each permanent target player controls with exactly one word in its
//	   name.
//	 • Discard all the cards in your hand, then draw that many cards.
//	 • Return target instant or sorcery card from your graveyard to your hand."
//
// Two different modes chosen as it is cast (CR 700.2), each resolved in the
// printed order (CR 608.2c). The word count is that of the permanent's name as
// the layers give it, a hyphenated word counting as one, read as the spell
// resolves. The third mode discards the whole hand and draws as many as were
// discarded, so an empty hand draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48d94218-a460-4974-82b9-d3a9cba9998e",
		Name:         "Very Cryptic Command",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRestrict | game.AnswerCombatGrant},
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Untap two target permanents.",
				effects.TargetPermanent("two target permanents").WithCount(2, 2),
				effects.S82OldB485UntapModeTargets),
			effects.ModeDoing("Tap each permanent target player controls with exactly one word in its name.",
				effects.TargetPlayer("target player"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.F169TapEachPermanentWithOneWordInItsName(ctx, t.ID)
				}),
			effects.ModeDoing("Discard all the cards in your hand, then draw that many cards.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					n, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
					if err != nil {
						return err
					}
					return effects.DrawCards{Player: ctx.Controller(), N: n}.Apply(ctx)
				}),
			effects.ModeDoing("Return target instant or sorcery card from your graveyard to your hand.",
				effects.TargetCardInGraveyard("target instant or sorcery card from your graveyard", effects.Or(effects.Instant(), effects.Sorcery()), effects.YouOwn()),
				effects.ReturnTheModesGraveyardTargetToHand),
		),
	})
}
