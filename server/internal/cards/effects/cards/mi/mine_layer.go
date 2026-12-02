package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mine Layer — Creature — Dwarf {3}{R}, 1/1 (Odyssey, S82 gap batch d016, #5613):
//
//	"{1}{R}, {T}: Put a mine counter on target land.
//	 Whenever a land with a mine counter on it becomes tapped, destroy it.
//	 When this creature leaves the battlefield, remove all mine counters from all
//	 lands."
//
// The first row is a counter on a land. The second is Blight's "becomes tapped"
// watch (a tap by any means, or by attacking, CR 701.26a) over every land, not one
// the Mine Layer enchants, so a land that carries a counter is destroyed the moment
// it taps, for mana or otherwise. The third trigger strips every mine counter from
// every land when the Mine Layer leaves, so the counters outlast it only until then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7cf29c48-ba07-4af3-b846-7f81046f4059",
		Name:         "Mine Layer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, {T}: Put a mine counter on target land.",
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == [16]byte{} {
					return nil
				}
				return effects.AddCounter{Target: id, Kind: effects.OldD016MineCounter, N: 1}.Apply(ctx)
			},
		}},
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
				AppliesTo: effects.OldD016LandBecameTappedWithAMineCounter,
				Key:       "Mine Layer — destroy the land that became tapped",
				Effect:    effects.OldB606DestroyTheBlocker,
			},
			effects.WhenThisLeaves("Mine Layer — remove all mine counters from all lands", effects.OldD016RemoveAllMineCounters),
		},
	})
}
