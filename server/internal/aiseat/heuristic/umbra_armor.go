package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// umbra_armor.go is Config.ShieldsSeeUmbraArmor (#9010).
//
// CR 702.89a: "Umbra armor is a static ability that appears on some
// Auras. 'Umbra armor' means 'If enchanted permanent would be destroyed,
// instead remove all damage marked on it and destroy this Aura.'" Like a
// regeneration shield it replaces a destruction by an effect, by lethal
// damage (CR 704.5g) or by deathtouch (CR 704.5h), and not a sacrifice,
// an exile or a bounce; unlike one, "can't be regenerated" doesn't stop
// it. The view counts the Auras that would (CardView.UmbraArmor), and
// killShielded reads the count, so removal (RemovalSeesShields) and
// combat (CombatSeesShields) treat the creature as shielded.
//
// In the bot242 audit (seed 2420406, turn 47) Captivating Crew, its 4
// damage doubled by Angrath's Marauders, blocked Bello, Bard of the
// Brambles, a 5/5 commander wearing Snake Umbra, for the kill: the Umbra
// was destroyed instead and the Crew died.
//
// Off, the count is dropped from the view (withoutUmbraArmor), as before.

// withoutUmbraArmor is v with every permanent's umbra armor count at 0.
// v's own cards are not written.
func withoutUmbraArmor(v protocol.GameView) protocol.GameView {
	copied := false
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].UmbraArmor == 0 {
			continue
		}
		if !copied {
			v.Battlefield.Cards = slices.Clone(v.Battlefield.Cards)
			copied = true
		}
		v.Battlefield.Cards[i].UmbraArmor = 0
	}
	return v
}
