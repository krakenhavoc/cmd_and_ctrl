package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grave Choice — Instant {2}{B} (Alchemy Horizons: Baldur's Gate; S82 GAP8
// batch g060, seam S8-34, #6479):
//
//	"Target opponent sacrifices a nontoken creature of their choice. If
//	 that creature had mana value 2 or less, conjure a duplicate of it into
//	 your hand. That duplicate perpetually gains prismatic."
//
// The sacrifice is the keyed one-seat run (Context.SacrificeThen), so the
// rest of the card is told which creature went. Its mana value is read from
// the card it left behind (a nontoken creature's mana value is its printed
// one, with any perpetual cost change it carries). The duplicate (S7-13) is
// conjured from those values, and prismatic (S8-34) is its keyed tail.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f24d0138-c3d9-48ba-9031-6249808b220b",
		Name:         "Grave Choice",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Sacrifices: "nontoken creature"})},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				return ctx.SacrificeThen(t.ID,
					effects.SacrificeSpec("a nontoken creature", effects.Creature(), effects.Not(effects.IsTokenPredicate())),
					"Grave Choice — sacrifice a nontoken creature", 1, graveChoiceDuplicate)
			}
			return nil
		},
	})
}

// graveChoiceDuplicate is "If that creature had mana value 2 or less,
// conjure a duplicate of it into your hand. That duplicate perpetually
// gains prismatic." An on-disk key.
var graveChoiceDuplicate = effects.RunThen("s82-gap8-g060/grave-choice-duplicate", func(ctx *effects.Context, r game.RunDone) error {
	cards := r.Sacrifices().Cards()
	if len(cards) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(cards[0])
	if !ok || c.ManaValue() > 2 {
		return nil
	}
	_, err := effects.ConjureDuplicatesOfCardsWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, c)
	return err
})
