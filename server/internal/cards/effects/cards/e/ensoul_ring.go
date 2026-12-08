package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ensoul Ring — Enchantment — Aura {1}{U} (Unknown Event, S82 GAP9 h018,
// S9-10, #6479):
//
//	"Enchant nonland permanent.
//	 Enchanted permanent is a Sol Ring. (It's no longer anything else.)"
//
// A static layer-1 copy effect (CR 707.2, CR 613.1a) of the card named
// Sol Ring, whose copiable values come from the catalog (CR 707.13, the
// Q2 (a) Oracle reference): the permanent is a colourless Artifact named
// Sol Ring with "{T}: Add {C}{C}" and nothing else of its own. Counters,
// status and other layers' effects stay (CR 707.2), and it is a copy for
// as long as the Aura is attached to it, ordered by the Aura's timestamp
// (CR 613.7e) against other copy effects (game/static_aura_copy.go). A
// token stays a token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0e9eaae-ecb0-4f2f-8f61-6a15319ebd36",
		Name:         "Ensoul Ring",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Nonland()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		EnchantedIsCopyOf: &game.EnchantedCopy{
			OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", // Sol Ring
			Label:    "Enchanted permanent is a Sol Ring. (It's no longer anything else.)",
		},
	})
}
