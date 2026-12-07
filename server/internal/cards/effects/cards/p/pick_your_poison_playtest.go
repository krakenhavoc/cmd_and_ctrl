package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pick Your Poison — Sorcery {3}{B}{G} (Mystery Booster 2 playtest, S82
// GAP9 h022):
//
//	"Choose any number of modes that total exactly 4. You may choose the
//	 same mode more than once.
//	 [1] Put a +1/+1 counter on target creature.
//	 [2] Create a 1/1 black Snake creature token with deathtouch.
//	 [4] All creatures get -2/-2 until end of turn."
//
// S9-12's exact mode total (game.ModeSpec.ExactTotal): the bracketed
// numbers are the bullets' weights, and the cast gate refuses a
// selection whose weights do not add up to exactly 4. Each repeat of the
// [1] bullet takes its own target (CR 700.2d), and the modes resolve in
// printed order (CR 608.2c).
func init() {
	sweep := effects.ModeDoing("All creatures get -2/-2 until end of turn.", nil,
		func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.BoostUntilEOT{Match: effects.Creature(), Power: -2, Toughness: -2, Label: "Pick Your Poison — -2/-2 until end of turn"}.Apply(ctx)
		})
	sweep.Purpose = game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 2}}
	effects.Register(effects.Spec{
		OracleID:     "191634b4-42e5-499f-a1a8-1d0407626be8",
		Name:         "Pick Your Poison",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseTotalExactly(4, true,
			effects.Pawprint(1, effects.ModeDoing("Put a +1/+1 counter on target creature.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				})),
			effects.Pawprint(2, effects.ModeDoing("Create a 1/1 black Snake creature token with deathtouch.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.TokenCard("1/1 black Snake with deathtouch"), N: 1}.Apply(ctx)
				})),
			effects.Pawprint(4, sweep),
		),
	})
}
