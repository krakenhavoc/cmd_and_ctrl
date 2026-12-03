package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Wiley Speedster — Legendary Creature — Human Artificer {3}{R}, 3/2
// (Unknown Event, S82 gap7 f078, #6479):
//
//	"At the beginning of combat on your turn, choose one —
//	 • Target creature gets +1/+0 and gains haste until end of turn.
//	 • The Wiley Speedster deals 1 damage to any target.
//	 • Create a Treasure token."
//
// A modal triggered ability (CR 700.2b, Ferocification's shape): the mode, and
// the target of the mode chosen, are picked as the trigger goes on the stack,
// so only the chosen bullet targets. The pump targets any creature, not only
// yours.
//
// No simplification.
func init() {
	t := effects.AtBeginningOfYourCombat("The Wiley Speedster — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOne(
		effects.ModeDoing("Target creature gets +1/+0 and gains haste until end of turn.",
			effects.TargetCreature("target creature"),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				target, ok := effects.ModeTarget(ctx, occ)
				if !ok {
					return nil
				}
				if err := (effects.BoostUntilEOT{Target: target.ID, Power: 1, Label: "The Wiley Speedster — +1/+0"}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: target.ID, Keywords: []string{"haste"}, Label: "The Wiley Speedster — haste"}.Apply(ctx)
			}),
		effects.ModeWithPurpose(effects.ModeDoing("The Wiley Speedster deals 1 damage to any target.",
			effects.TargetAny(),
			effects.DealFixedDamageToModesTarget(1)),
			game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 1))}),
		effects.ModeWithPurpose(effects.ModeDoing("Create a Treasure token.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
			}), game.Purpose{Tokens: 1}),
	)
	effects.Register(effects.Spec{
		OracleID:     "1a0ff3b5-cd25-4803-a7ee-614348b4e0aa",
		Name:         "The Wiley Speedster",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
