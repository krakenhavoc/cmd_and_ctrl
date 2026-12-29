package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spectacle of Destruction — Enchantment {1}{B} (Alchemy: Aetherdrift, S82
// GAP7 batch f106, #6479):
//
//	"Whenever one or more creatures die, put a wreck counter on this
//	 enchantment.
//	 At the beginning of your upkeep, if this enchantment has one or more
//	 wreck counters on it, remove a wreck counter from it and seek a
//	 nonland card."
//
// The first ability is one trigger per batch of deaths (OncePerBatch), for
// any creature of any controller. The second has an intervening "if" (CR
// 603.4): a wreck counter when the upkeep begins and again as it resolves;
// it removes one, then seeks (seek.go, seam S7-03). The seek happens only if
// the counter was removed.
//
// No simplification.
func init() {
	const ifCounter = "this enchantment has one or more wreck counters on it"
	effects.Register(effects.Spec{
		OracleID:     "5c7f81ef-3c11-423c-a158-951275881f0b",
		Name:         "Spectacle of Destruction",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.OncePerBatch(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			}, "Spectacle of Destruction — put a wreck counter on this enchantment",
				effects.Do(effects.CounterOnThis{Kind: "wreck", N: 1})))),
			effects.InterveningIf(effects.CondBoard{
				Name: ifCounter,
				Test: func(ctx *effects.Context) bool { return spectacleHasWreckCounter(ctx.Game, ctx.Item.SourceCardID) },
			}, effects.On(game.EventBeginUpkeep, effects.AllOf(effects.ByYou, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return spectacleHasWreckCounter(g, source.InstanceID)
			}), "Spectacle of Destruction — remove a wreck counter from it and seek a nonland card",
				effects.Do(effects.Instruction(spectacleRemoveAndSeek)))),
		},
	})
}

func spectacleHasWreckCounter(g *game.Game, id uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(id)
	return ok && effects.OnBattlefield(g, id) && c.Counters["wreck"] > 0
}

func spectacleRemoveAndSeek(ctx *effects.Context) error {
	if !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) || !spectacleHasWreckCounter(ctx.Game, ctx.Item.SourceCardID) {
		return nil
	}
	if err := ctx.Game.AddCounterForEffect(ctx.Item.SourceCardID, "wreck", -1); err != nil {
		return err
	}
	return effects.Seek{N: 1, Match: effects.SeekNonland}.Apply(ctx)
}
