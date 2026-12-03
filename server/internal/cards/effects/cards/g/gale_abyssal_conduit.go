package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gale, Abyssal Conduit — Legendary Creature — Human Wizard {3}{U}{B}, 4/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Whenever you cast an instant or sorcery spell, each opponent loses 2 life."
//
// A cast trigger over instants and sorceries (Balmor's), so a copy of a spell
// triggers nothing; each opponent still in the game loses 2 life (a life
// change, not damage) when the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1c3105d2-21cf-47f1-a615-bb7a0d5e3d8d",
		Name:         "Gale, Abyssal Conduit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Gale, Abyssal Conduit — each opponent loses 2 life",
				effects.Do(effects.EachOpponentLosesLife{N: 2})),
		},
	})
}
