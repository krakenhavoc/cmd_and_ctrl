package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Geometric Weird — Creature — Weird {R} 1/1 (Mystery Booster 2 playtest,
// S82 GAP8 g048, seam S8-30, #6479):
//
//	"At the beginning of each end step, you may have Geometric Weird's base
//	 power and toughness each become equal to the greatest number of spells
//	 and abilities from different sources that were on the stack
//	 simultaneously that turn."
//
// The number is the turn's high-water mark of distinct sources on the stack
// (game/stack_sources_tally.go), raised each time something is put onto the
// stack and reset as the turn begins; this trigger itself is on the stack as
// it resolves, so the mark is at least 1. The new base power and toughness
// are a layer 7b set with no duration (CR 613.4b): they last until the Weird
// leaves the battlefield, and a later end step's answer overrides an earlier
// one by timestamp. "You may" is asked as the trigger resolves (CR 603.5).
//
// No simplification.
func init() {
	const label = "Geometric Weird — its base power and toughness each become the greatest number of sources on the stack at once this turn"
	effects.Register(effects.Spec{
		OracleID:     "e98a32a0-678e-4410-a8ce-6b062c16c319",
		Name:         "Geometric Weird",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventBeginEndStep, func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source != nil
			}, label, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				if ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
					return nil
				}
				n := ctx.Game.MostStackSourcesThisTurnForEffect()
				return effects.ScopedEffectFor{
					Target:   ctx.Source(),
					Mods:     game.SetBasePTMods(n, n),
					Duration: game.IndefiniteDuration(),
					Label:    "Geometric Weird — base power and toughness",
				}.Apply(ctx)
			}))), "Have Geometric Weird's base power and toughness become the greatest number of sources on the stack at once this turn?"),
		},
	})
}
