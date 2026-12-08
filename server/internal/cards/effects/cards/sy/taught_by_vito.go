package cardssy

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Taught by Vito — Enchantment — Aura {2}{B} (Un-known Event playtest; S82 GAP9 seam
// S9-04, batch h011, #6479):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)
//	 When you cast Taught by Vito, draw a card.
//	 Enchanted creature gets +1/+1 and has lifelink."
//
// The Commander enchantment (effects.CommanderEnchantmentSpec, seam S9-04):
// cast on a commander creature on the battlefield or on a commander in your
// command zone, and attached to that commander wherever it goes among the
// face-up zones. The statics are the Aura's, read of the enchanted creature
// while the commander is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.CommanderEnchantmentSpec("bacc4fcc-9148-4744-a9d5-7114bec09798", "Taught by Vito",
		effects.PumpAttached(1, 1), effects.GrantToAttached("lifelink")))
}
