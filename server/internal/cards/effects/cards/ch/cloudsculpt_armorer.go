package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cloudsculpt Armorer — Creature — Jellyfish Artificer {3}{U}, 3/3 (Alchemy:
// Edge of Eternities, Arena; S82 GAP8 g047, S8-29, #6479):
//
//	"When this creature enters, put a shield counter on target artifact or
//	 creature.
//	 Whenever one or more counters are removed from a permanent you control,
//	 seek a nonland card."
//
// The removal is read off EventCounterPlaced, which fires for a placement
// and a removal alike with the count after the change: a lower count than
// the engine's read of the count before it (Game.CounterCountBeforeForEffect,
// effects.CountersRemovedFromYourPermanent) is a removal. "One or more" is
// one trigger per permanent per event batch (CR 603.2c): two kinds removed
// from one permanent at once trigger once, removals from two permanents
// trigger twice. The SBA cancel of +1/+1 and -1/-1 counters (CR 704.5q)
// removes counters too, and so triggers it. Seek is S7-03's.
//
// No simplification.
func init() {
	removed := effects.OncePerBatch(effects.On(game.EventCounterPlaced, effects.CountersRemovedFromYourPermanent,
		"Cloudsculpt Armorer — seek a nonland card", effects.Do(effects.Seek{N: 1, Match: effects.SeekNonland})))
	removed.BatchKey = func(ev game.Event, _ *game.Card, _ *game.Game) string { return ev.Target.String() }
	effects.Register(effects.Spec{
		OracleID:     "f7ca30e2-2414-4118-b253-89312cdb49e1",
		Name:         "Cloudsculpt Armorer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Cloudsculpt Armorer — put a shield counter on target artifact or creature",
				effects.Do(effects.Instruction(effects.ShieldCounterOnFirstTarget))),
				effects.TargetPermanent("target artifact or creature", effects.Or(effects.Artifact(), effects.Creature()))),
			removed,
		},
	})
}
