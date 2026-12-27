package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gale, Primeval Conduit — Legendary Creature — Human Wizard {3}{G}{U}, 4/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Whenever you cast an instant or sorcery spell, put two +1/+1 counters on
//	 target creature."
//
// A targeted cast trigger over instants and sorceries (Rutherford's shape): the
// creature is chosen as the trigger goes on the stack and gets the counters if
// it is still a legal target as the trigger resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01a83bd6-8c4f-4025-8f78-f5c4837c1a22",
		Name:         "Gale, Primeval Conduit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Gale, Primeval Conduit — put two +1/+1 counters on target creature",
					effects.Do(effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 2})),
				effects.TargetCreature("target creature")),
		},
	})
}
