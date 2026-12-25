package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gift of the Viper — Instant {G} (Modern Horizons 3, #5467):
//
//	"Put a +1/+1 counter, a reach counter, and a deathtouch counter on
//	 target creature. Untap it."
//
// Sagu Pummeler's counters with a deathtouch counter beside the reach
// one (CR 122.1b: each keyword counter gives the creature that keyword
// for as long as it stays), then Acrobatic Leap's untap. A target gone
// by resolution gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b1a59db-0ffc-490b-a881-c8192f3747db",
		Name:         "Gift of the Viper",
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.LastingBenefit(0, 1, 1, "reach", "deathtouch")), game.AnswerPump|game.AnswerCombatGrant),
		Completeness: effects.CompletenessFull,
		Targets:      effects.Beneficial(effects.TargetCreature("target creature")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				for _, kind := range []string{game.CounterPlusOne, game.CounterReach, game.CounterDeathtouch} {
					if err := (effects.AddCounter{Target: t.ID, Kind: kind, N: 1}).Apply(ctx); err != nil {
						return err
					}
				}
				return effects.UntapTarget{Target: t.ID}.Apply(ctx)
			}
			return nil
		},
	})
}
