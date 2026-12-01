package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Divine Intervention — Enchantment {6}{W}{W} (Legends, S82 OLD batch 873, #5639):
//
//	"This enchantment enters with two intervention counters on it.
//	 At the beginning of your upkeep, remove an intervention counter from this
//	 enchantment.
//	 When you remove the last intervention counter from this enchantment, the
//	 game is a draw."
//
// Celestial Convergence's shape: Midnight Oil's enters-with-counters
// replacement, and an upkeep trigger that removes one counter and, when that
// was the last one, draws the game (CR 104.4c) for every player still in it.
// The "when you remove the last counter" reflexive ability is folded into the
// upkeep resolution: nothing can come between the removal and the draw that a
// player could act on, since nothing else removes these counters.
func init() {
	const kind = "intervention"
	effects.Register(effects.Spec{
		OracleID:     "0158a440-6573-4f12-958b-a5f0cf190d5b",
		Name:         "Divine Intervention",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(kind, 2, "Divine Intervention — enters with two intervention counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Divine Intervention — remove an intervention counter; if it was the last one, the game is a draw",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					g := ctx.Game
					if !effects.OnBattlefield(g, ctx.Source()) || effects.SourceIsNewObject(g, ctx.Item) {
						return nil
					}
					c, ok := g.LookupCardForEffect(ctx.Source())
					if !ok || c.Counters[kind] <= 0 {
						return nil
					}
					if err := (effects.AddCounter{Target: ctx.Source(), Kind: kind, N: -1}).Apply(ctx); err != nil {
						return err
					}
					if c, ok = g.LookupCardForEffect(ctx.Source()); !ok || c.Counters[kind] > 0 {
						return nil
					}
					return effects.DrawTheGame{}.Apply(ctx)
				}))),
		},
	})
}
