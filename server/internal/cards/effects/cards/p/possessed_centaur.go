package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Possessed Centaur — Creature — Centaur Horror (Torment, #5612):
//
//	"Trample
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target
//	 green creature.""
//
// OldD006Possessed: the +1/+1, the colour and the granted ability are each a
// self-modifier read live on every recompute, so they come and go with the
// seventh card. Trample is printed.
//
// No simplification.
func init() {
	effects.Register(effects.OldD006Possessed("2fd1707b-917c-4842-a5c6-dfffbedcf918", "Possessed Centaur", "trample", "G", "green"))
}
