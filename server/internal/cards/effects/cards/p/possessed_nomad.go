package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Possessed Nomad — Creature — Human Nomad Horror (Torment, #5612):
//
//	"Vigilance
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target
//	 white creature.""
//
// OldD006Possessed: the +1/+1, the colour and the granted ability are each a
// self-modifier read live on every recompute, so they come and go with the
// seventh card. Vigilance is printed.
//
// No simplification.
func init() {
	effects.Register(effects.OldD006Possessed("9bf9870e-32a3-494c-bd42-f9f013463619", "Possessed Nomad", "vigilance", "W", "white"))
}
