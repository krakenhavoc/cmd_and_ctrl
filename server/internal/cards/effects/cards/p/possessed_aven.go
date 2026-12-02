package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Possessed Aven — Creature — Bird Soldier Horror (Torment, #5612):
//
//	"Flying
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target
//	 blue creature.""
//
// OldD006Possessed: the +1/+1, the colour and the granted ability are each a
// self-modifier read live on every recompute, so they come and go with the
// seventh card. Flying is printed.
//
// No simplification.
func init() {
	effects.Register(effects.OldD006Possessed("1a5f1670-3e71-4379-90ee-a883c8dc6070", "Possessed Aven", "flying", "U", "blue"))
}
