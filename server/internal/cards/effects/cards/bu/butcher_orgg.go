package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Butcher Orgg — Creature — Orgg {4}{R}{R}{R}, 6/6 (Onslaught; S82 seam
// S10-19, batch j020):
//
//	"You may assign this creature's combat damage divided as you choose
//	 among defending player and/or any number of creatures they control."
//
// The S10-19 seam (game/divide_among_defender.go): in the combat damage step
// its controller is asked for any division of its damage among the
// defending player and that player's creatures, blocking or not, with no
// lethal damage owed, or for the damage it would assign anyway. When it
// attacks a planeswalker or battle, the player share goes to the defending
// player, and the attacked permanent is listed only as the ordinary
// assignment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:             "6656d47a-9490-46ee-a6ed-7cbcab7539c8",
		Name:                 "Butcher Orgg",
		Completeness:         effects.CompletenessFull,
		DividesAmongDefender: true,
	})
}
