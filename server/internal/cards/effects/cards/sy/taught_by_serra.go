package cardssy

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Taught by Serra — Enchantment — Aura {2}{W} (Un-known Event playtest; S82 GAP9 seam
// S9-04, batch h011, #6479):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)
//	 When you cast Taught by Serra, draw a card.
//	 Enchanted creature has flying and vigilance."
//
// The Commander enchantment (effects.CommanderEnchantmentSpec, seam S9-04):
// cast on a commander creature on the battlefield or on a commander in your
// command zone, and attached to that commander wherever it goes among the
// face-up zones. The statics are the Aura's, read of the enchanted creature
// while the commander is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.CommanderEnchantmentSpec("2297d696-6873-43a2-8a97-c260a93e3b49", "Taught by Serra",
		effects.GrantToAttached("flying", "vigilance")))
}
