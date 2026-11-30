package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lifeblood — Enchantment {2}{W}{W} (Legends, S82 OLD batch 880, #5639):
//
//	"Whenever a Mountain an opponent controls becomes tapped, you gain 1 life."
//
// Roots of Life's tap-or-attack watcher aimed at an opponent's Mountain: a tap
// event, or an attack that tapped the land, on a land with the Mountain
// subtype that a player other than the Lifeblood's controller controls.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a205cbbf-b16f-44c0-9299-175c36cd86db",
		Name:         "Lifeblood",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack},
				effects.S82OldB809OpponentsLandOfTypeBecameTapped("Mountain"),
				"Lifeblood — you gain 1 life",
				effects.Do(effects.GainLife{Amount: 1})),
		},
	})
}
