package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Damn — Sorcery {B}{B} (EDHREC rank 346):
//
//	"Destroy target creature. A creature destroyed this way can't be
//	 regenerated.
//	 Overload {2}{W}{W} (You may cast this spell for its overload
//	 cost. If you do, change "target" in its text to "each.")"
//
// A Doom Blade that is also a Wrath of God. Overload carries both
// halves: the {2}{W}{W} paid instead of the {B}{B}, and the deletion
// of the target clause that turns "target creature" into "each
// creature", announced with no targets and so unfizzleable.
//
// S23: the overloaded half is DestroyAllMatching, so the creatures
// die as one event and the aristocrats payoffs see all of them.
//
// "A creature destroyed this way can't be regenerated" is
// ENFORCED as of #667 (CR 701.19c), on both halves: the targeted
// destruction and the overloaded sweep each carry the rider.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b01d61cc-9844-4191-86a0-f2db6d42d6e5",
		Name:         "Damn",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove}, // #6662: destroys or exiles what it targets
		Targets:      effects.TargetCreature("target creature"),
		AlternativeCosts: []game.AlternativeCost{
			effects.CostWithPurpose(effects.Overload("{2}{W}{W}"), game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}}),
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if ctx.PaidAltCost("overload") {
				return effects.DestroyAllMatching{Match: effects.Creature(), CantBeRegenerated: true}.Apply(ctx)
			}
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.DestroyTarget{Target: item.Targets[0].ID, CantBeRegenerated: true}.Apply(ctx)
		},
	})
}
