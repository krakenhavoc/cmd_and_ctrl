package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Embiggen — Instant {G} (Unfinity, S82 gap batch f049, #6479):
//
//	"Until end of turn, target non-Brushwagg creature gets +1/+1 for each
//	 supertype, card type, and subtype it has."
//
// The count is read once, as the spell resolves (CR 611.2c): the target's
// effective supertypes and card types, and its distinct subtypes, every
// creature type among them when it is a changeling (CR 702.73a). "Non-
// Brushwagg" is read through the same changeling rule, so a changeling is not
// a legal target. A target that is no longer a creature, or has gone, gets
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b7335e2-0e79-4406-84c1-d6b707cb72c3",
		Name:         "Embiggen",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Targets:      effects.TargetCreature("target non-Brushwagg creature", effects.Not(effects.HasSubtype("Brushwagg"))),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !effects.OnBattlefield(ctx.Game, t.ID) {
				return nil
			}
			c, found := ctx.Game.LookupCardForEffect(t.ID)
			if !found || !c.IsCreature() {
				return nil
			}
			n := CountTypesAndSubtypes(&c)
			return effects.BoostUntilEOT{Target: t.ID, Power: n, Toughness: n, Label: "Embiggen — +1/+1 for each supertype, card type and subtype"}.Apply(ctx)
		},
	})
}

// CountTypesAndSubtypes is "each supertype, card type, and subtype it has":
// the effective supertypes and card types, and the distinct subtypes of every
// kind, with every creature type counted for a changeling (CR 702.73a).
func CountTypesAndSubtypes(c *game.Card) int {
	eff := c.Effective()
	subs := map[string]struct{}{}
	for _, s := range eff.Subtypes {
		subs[s] = struct{}{}
	}
	if game.HasAllCreatureTypes(c) {
		for _, s := range game.AllCreatureTypes {
			subs[s] = struct{}{}
		}
	}
	return len(eff.Supertypes) + len(eff.Types) + len(subs)
}
