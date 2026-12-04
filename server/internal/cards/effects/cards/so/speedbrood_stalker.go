package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Speedbrood Stalker — Creature — Insect Assassin {3}{B}{B}, 3/4 (Alchemy:
// Aetherdrift, S82 GAP7 f093, #6479):
//
//	"Flying, lifelink
//	 When this creature enters, choose target opponent. Secretly choose a
//	 creature or planeswalker that player controls. That player sacrifices a
//	 creature or planeswalker of their choice, then sacrifices the chosen
//	 permanent."
//
// The opponent is the only target; the choice is a resolution-time pick
// by the controller (it does not target, so hexproof does not matter) that
// only the controller is asked. The opponent's own sacrifice is a keyed
// prompt run; the chosen permanent is sacrificed after it, only if it is
// still the same permanent that player controls (CR 400.7, 701.21a), so a
// player who sacrificed the chosen one themselves loses nothing more.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fbba3b02-76d7-4d08-9dbd-824bc63d2222",
		Name:            "Speedbrood Stalker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Speedbrood Stalker — secretly choose a permanent; target opponent sacrifices a creature or planeswalker, then the chosen permanent",
					effects.OldF093StalkerEnters),
				effects.TargetPlayer("target opponent", effects.Opponent()),
			),
		},
	})
}
