package cardssy

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Taught by Bruce Tarl — Enchantment — Aura {3}{R} (Un-known Event playtest; S82 GAP9 seam
// S9-04, batch h011, #6479):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)
//	 When you cast Taught by Bruce Tarl, draw a card.
//	 Enchanted creature has double strike and protection from Oxen."
//
// The Commander enchantment (effects.CommanderEnchantmentSpec, seam S9-04):
// cast on a commander creature on the battlefield or on a commander in your
// command zone, and attached to that commander wherever it goes among the
// face-up zones. The statics are the Aura's, read of the enchanted creature
// while the commander is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.CommanderEnchantmentSpec("c0d47f91-1eb2-4421-8293-e6158b2999f0", "Taught by Bruce Tarl",
		effects.GrantToAttached("double strike", "protection from Oxen")))
}
