package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spitfire Handler — Creature — Goblin {1}{R}, 1/1 (Onslaught, S82, #5610):
//
//	"This creature can't block creatures with power greater than this
//	 creature's power.
//	 {R}: This creature gets +1/+0 until end of turn."
//
// Champion of Lambholt's blocker-side pair rule with the comparison turned
// round: the Handler (OnSelf) may not be paired with an attacker whose power
// is greater than its own, both read live through the layers as the block is
// declared (CR 509.1b), so a pump with {R} before blocks widens what it may
// block. The pump is Dread Shade's row.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01990628-12b4-49c9-af3d-03120891efc4",
		Name:         "Spitfire Handler",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBlockAttackers(effects.OnSelf(), effects.PowerGreaterThanSource(),
				"it can't block creatures with power greater than its power"),
		},
		Activated: []effects.ActivatedAbility{effects.SelfPumpRow("Spitfire Handler", "{R}", 1, 0)},
	})
}
