package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lethe Lake — Plane — Arkhos (Planechase Anthology, S82 gap7, #6479):
//
//	"At the beginning of your upkeep, mill ten cards.
//	 Whenever chaos ensues, target player mills ten cards."
//
// A plane (ADR 0216 §6). The upkeep ability is the planar controller's (the
// active player, CR 901.6) and mills their own library; a library with fewer
// cards mills what it has and nobody loses for it (CR 701.17b). The chaos
// ability (CR 311.7) mills the target player's library, and does nothing if that
// player is no longer a legal target as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85592710-8637-4726-8b92-552b9be677c0",
		Name:         "Lethe Lake",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Lethe Lake — mill ten cards", effects.Do(effects.MillCards{N: 10})),
			effects.Targeting(effects.WheneverChaosEnsues("Lethe Lake — target player mills ten cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					return effects.MillCards{Player: p, N: 10}.Apply(ctx)
				}),
				effects.TargetPlayer("target player")),
		},
	})
}
