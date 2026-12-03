package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Theros Charm — Instant {3}{W} (Unknown Event, S82 gap7 f079, #6479):
//
//	"Choose one —
//	 • Idyllic Tutor (Search for an enchantment.)
//	 • Revoke Existence (Exile an artifact or enchantment.)
//	 • Reprisal (Destroy a creature with power 4 or greater. It can't be
//	   regenerated.)"
//
// Each bullet is the named card's whole text: Idyllic Tutor's reveal-and-hand
// search, Revoke Existence's exile and Reprisal's power-4 destroy. A bullet
// reads its own target group (CR 608.2b), so a creature shrunk below 4 in
// response is no longer legal and the bullet does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb479236-e08f-4b9d-be21-dea3e2be4e15",
		Name:         "Theros Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Idyllic Tutor — Search your library for an enchantment card, reveal it, put it into your hand, then shuffle.", nil,
				func(item *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.B06TutorToHand("Theros Charm — an enchantment card", func(c game.Card) bool { return c.IsEnchantment() })(item, ctx)
				}), game.Purpose{Tutors: 1}),
			effects.ModeWithPurpose(effects.ModeDoing("Revoke Existence — Exile target artifact or enchantment.",
				effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.ExileTarget{Target: t.ID}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerRemove}),
			effects.ModeWithPurpose(effects.ModeDoing("Reprisal — Destroy target creature with power 4 or greater. It can't be regenerated.",
				effects.TargetCreature("target creature with power 4 or greater", effects.PowerGE(4)),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.DestroyTarget{Target: t.ID, CantBeRegenerated: true}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerRemove}),
		),
	})
}
