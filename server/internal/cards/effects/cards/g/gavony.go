package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gavony — Plane — Innistrad (March of the Machine Commander, S82 gap7 f001,
// #6479):
//
//	"All creatures have vigilance.
//	 Whenever chaos ensues, creatures you control gain indestructible until
//	 end of turn."
//
// A plane (ADR 0216 §6): the static is a layer-6 keyword grant (CR 613.1f)
// to every creature on the battlefield, any player's, read from the command
// zone while the plane is face up (CR 901.7). The chaos ability (CR 311.7)
// locks in the planar controller's creatures as it resolves (CR 611.2c): one
// that enters later this turn is not indestructible.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2387edac-765b-4502-bd3d-88be8ba7d0a4",
		Name:         "Gavony",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature()
			}, "vigilance"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Gavony — creatures you control gain indestructible until end of turn",
				effects.Do(effects.GrantKeywordUntilEOT{
					Match:    effects.And(effects.Creature(), effects.YouControl()),
					Keywords: []string{"indestructible"},
					Label:    "Gavony — indestructible until end of turn",
				})),
		},
	})
}
