package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghirapur Grand Prix — Plane — Avishkar (Unknown Event):
//
//	"When you planeswalk here, all players start their engines! (If you
//	 have no speed, it starts at 1. It increases once on each of your
//	 turns when an opponent loses life. Max speed is 4.)
//	 At the beginning of your end step, put X +1/+1 counters on target
//	 creature you control, where X is your speed.
//	 When you planeswalk away from Ghirapur Grand Prix, each player with
//	 the highest speed among players creates three Treasure tokens."
//
// Speed is the engine's (ADR 0138): "start your engines" as an instruction is
// game.StartEnginesForEffect (CR 702.179a: only a player with no speed gets
// speed 1). "Your" end step and speed are the planar controller's (CR 901.6).
// The planeswalk-away trigger looks back at the plane as it left; the
// players tied for the highest speed each create the Treasures.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6515e8d6-26ff-4716-a62d-a5847d0933e7",
		Name:         "Ghirapur Grand Prix",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Ghirapur Grand Prix — all players start their engines",
				func(g *game.Game, item *game.StackItem) error {
					for _, seat := range effects.ApnapLivingSeats(g) {
						g.StartEnginesForEffect(seat)
					}
					return nil
				}),
			effects.Targeting(effects.AtYourEndStep("Ghirapur Grand Prix — put X +1/+1 counters on target creature you control, where X is your speed",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					n := effects.YourSpeed(g, item.Controller)
					if n <= 0 {
						return nil
					}
					return effects.AddCounter{Target: t, Kind: game.CounterPlusOne, N: n}.Apply(ctx)
				}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
			effects.WhenYouPlaneswalkAwayFromThis("Ghirapur Grand Prix — each player with the highest speed creates three Treasure tokens",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, seat := range g.HighestSpeedPlayersForEffect() {
						if err := (effects.CreateToken{Controller: seat, Template: effects.TreasureToken(), N: 3}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
