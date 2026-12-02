package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elemental Resonance — Enchantment — Aura {2}{G}{G} (Dissension, S82 OLD gap
// d070, #5598):
//
//	"Enchant permanent
//	 At the beginning of your first main phase, add mana equal to enchanted
//	 permanent's mana cost. (Mana cost includes color. If a mana symbol has
//	 multiple colors, choose one.)"
//
// The beginning of the turn's one precombat main phase (CR 505.1b), by the
// Aura's controller, not the enchanted permanent's. The mana is added as the
// trigger resolves, read from the enchanted permanent then (OldD070ManaForCost):
// colourless numbers and {C}, one mana of each coloured symbol, a pick for a
// multi-colour symbol, none for {X} (0 on the battlefield) and none for {S},
// which names no type of mana to add. A land, a token or a face-down permanent
// has no mana cost and gives nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f4ff059-e505-4746-ba4f-6b78a502f523",
		Name:         "Elemental Resonance",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.AtYourPrecombatMain("Elemental Resonance — add mana equal to enchanted permanent's mana cost", effects.OldD070AddManaEqualToEnchantedCost),
		},
	})
}
