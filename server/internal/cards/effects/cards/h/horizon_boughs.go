package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Horizon Boughs — Plane — Pyrulea (Planechase Anthology, S82 gap7, #6479):
//
//	"All permanents untap during each player's untap step.
//	 Whenever chaos ensues, you may search your library for up to three basic
//	 land cards, put them onto the battlefield tapped, then shuffle."
//
// A plane (ADR 0216 §6). The static is an untap-step permission over every
// permanent, read from the command zone while the plane is face up (CR 901.7,
// CR 502.3): the active player's own permanents untap anyway, and everyone
// else's join the step (the untap-step permissions now walk the face-up planar
// cards beside the battlefield and the emblems). The chaos ability (CR 311.7) is
// the planar controller's optional search: up to three basic land cards, tapped,
// then shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "065346cd-cd81-478e-8a62-2c7ea421bdcd",
		Name:         "Horizon Boughs",
		Completeness: effects.CompletenessFull,
		UntapStep: []game.UntapStepPermission{{
			Label: "All permanents untap during each player's untap step.",
			AppliesTo: func(_ *game.Game, _ *game.Card, activePlayer uuid.UUID) bool {
				return activePlayer != uuid.Nil
			},
			Untaps: func(_ *game.Game, _, _ *game.Card) bool { return true },
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Horizon Boughs — you may search for up to three basic land cards, put them onto the battlefield tapped, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:        item.Controller,
						Predicate:     effects.IsBasicLand,
						Dest:          game.ZoneBattlefield,
						Limit:         3,
						Optional:      true,
						Shuffle:       true,
						TappedOnEntry: true,
						Reason:        "Horizon Boughs",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
