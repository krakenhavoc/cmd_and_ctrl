package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Possessed Barbarian — Creature — Human Barbarian Horror (Torment, #5612):
//
//	"First strike
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target
//	 red creature.""
//
// OldD006Possessed: the +1/+1, the colour and the granted ability are each a
// self-modifier read live on every recompute, so they come and go with the
// seventh card. First strike is printed.
//
// No simplification.
func init() {
	effects.Register(effects.OldD006Possessed("ee51365b-9f36-44a7-8706-ae5b2f86bd29", "Possessed Barbarian", "first strike", "R", "red"))
}
