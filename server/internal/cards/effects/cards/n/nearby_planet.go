package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nearby Planet — Land (Unfinity, S82 gap batch f049, #6479):
//
//	"Rangeling (This card is every land type, including Plains, Island,
//	 Swamp, Mountain, Forest, Desert, Gate, Lair, Locus, and all those
//	 Urza's ones.)
//	 This land enters tapped.
//	 When this land enters, sacrifice it unless you pay {1}."
//
// Rangeling is the land types' changeling (CR 205.3i lists seventeen). On the
// battlefield a layer-4 static gives the land all of them, so the basic ones
// give it the five intrinsic mana abilities of CR 305.6 and it taps for any
// color; in every other zone the card's own OffBattlefield record names them
// (CR 113.6c), so a search for a Plains card or an Island in hand finds it.
// The tapped entry and the pay-or-sacrifice trigger are Rupture Spire's,
// without Rupture Spire's own any-color ability.
//
// No simplification.
func init() {
	spec := effects.EntersTappedSacrificeUnlessPaySpec("19d34126-8266-4da1-b7ef-67ecfa2dbbee", "Nearby Planet")
	spec.ManaAbilities = nil
	spec.OffBattlefield = &game.OffBattlefieldSelf{Subtypes: append([]string(nil), rangelingLandTypes...)}
	spec.Static = []game.StaticAbility{{
		Label:     "Rangeling — this card is every land type.",
		Layer:     game.Layer4Type,
		AppliesTo: effects.SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			for _, want := range rangelingLandTypes {
				found := false
				for _, have := range c.Subtypes {
					if have == want {
						found = true
						break
					}
				}
				if !found {
					c.Subtypes = append(c.Subtypes, want)
				}
			}
		},
	}}
	effects.Register(spec)
}

// rangelingLandTypes is every land type (CR 205.3i).
var rangelingLandTypes = []string{
	"Cave", "Desert", "Forest", "Gate", "Island", "Lair", "Locus", "Mine", "Mountain", "Plains",
	"Planet", "Power-Plant", "Sphere", "Swamp", "Tower", "Town", "Urza's",
}
