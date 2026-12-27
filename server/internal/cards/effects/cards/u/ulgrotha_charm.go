package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ulgrotha Charm — Instant {2}{U} (Unknown Event, S82 gap7 f080, #6479):
//
//	"Choose one —
//	 • Merchant Scroll (Search for a blue instant.)
//	 • Memory Lapse (Counter a spell and put it on top of its owner's library.)
//	 • Forget (Target player discards 2, then draws that many.)"
//
// Each bullet is the named card's whole text: Merchant Scroll's reveal-and-hand
// search for a blue instant, Memory Lapse's counter that tucks the spell on top
// of its OWNER's library, and Forget's two discards followed by a draw sized
// off the cards that really left the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "065cb9e3-138a-4305-9ad2-7c8b28562445",
		Name:         "Ulgrotha Charm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Merchant Scroll — Search your library for a blue instant card, reveal it, put it into your hand, then shuffle.", nil,
				func(item *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.B06TutorToHand("Ulgrotha Charm — a blue instant card", func(c game.Card) bool {
						return c.IsInstant() && c.HasColorWord("U")
					})(item, ctx)
				}), game.Purpose{Tutors: 1}),
			effects.ModeDoing("Memory Lapse — Counter target spell. If that spell is countered this way, put it on top of its owner's library instead of into that player's graveyard.",
				effects.TargetSpell("target spell"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.CounterToLibrary{
						StackID:   t.ID,
						Placement: game.LibraryPlaceTop,
						Label:     "Ulgrotha Charm — put it on top of its owner's library",
					}.Apply(ctx)
				}),
			effects.ModeWithPurpose(effects.ModeDoing("Forget — Target player discards two cards, then draws as many cards as they discarded this way.",
				effects.TargetPlayer("target player"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetPlayer {
						return nil
					}
					return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player: t.ID,
						Source: item.SourceCardID,
						N:      2,
					}, ulgrothaCharmDiscarded, nil)
				}), effects.ForTargets(game.TargetPurpose{Slot: 0, Draws: 2, Discards: 2})),
		),
	})
}

// ulgrothaCharmDiscarded is "then draws as many cards as they discarded this
// way". An on-disk key: never renamed, never reused.
var ulgrothaCharmDiscarded = game.RegisterDiscardThen("choose-cards/s82-old-f080-ulgrotha-charm-discarded", func(g *game.Game, r game.DiscardsDone) error {
	n := r.Discarded.Count()
	if n <= 0 {
		return nil
	}
	return g.DrawNForEffect(r.Player, n)
})
