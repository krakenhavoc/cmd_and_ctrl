package cardssy

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Taught by Narset — Enchantment — Aura {1}{U} (Un-known Event playtest; S82
// GAP9 seam S9-04, batch h011, #6479):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)
//	 When you cast Taught by Narset, draw a card.
//	 Enchanted creature has prowess and ward {2}."
//
// The Commander enchantment (effects.CommanderEnchantmentSpec, seam S9-04).
// Prowess is a layer-6 grant; ward is a triggered ability (CR 702.21a), so
// it is granted the way Brotherhood Regalia grants it: the Aura carries the
// ward trigger for the creature it is attached to (WardAttached), live only
// while that commander is on the battlefield.
//
// No simplification.
func init() {
	spec := effects.CommanderEnchantmentSpec("e5c49707-17f7-442e-94a2-d928148cf365", "Taught by Narset",
		effects.GrantToAttached("prowess"))
	spec.Triggered = append(spec.Triggered, effects.WardAttached(effects.WardMana("{2}"), "Taught by Narset — ward {2}"))
	effects.Register(spec)
}
