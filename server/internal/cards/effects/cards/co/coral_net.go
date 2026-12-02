package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Coral Net — Enchantment — Aura {U} (Torment, S82 gap d002, #5612):
//
//	"Enchant green or white creature
//	 Enchanted creature has 'At the beginning of your upkeep, sacrifice this
//	 creature unless you discard a card.'"
//
// Inevitable End's granted upkeep trigger, with Solitary Confinement's
// sacrifice-unless-discard. "Your" is the enchanted creature's controller.
// The enchant clause (green or white) is read as it stands every time
// state-based actions look (CR 704.5m).
//
// No simplification.
func init() {
	const grant = "coral-net/upkeep-sacrifice-unless-discard"
	effects.Register(effects.Spec{
		OracleID:     "20b8911e-6701-485c-ac62-2b3cc79ec288",
		Name:         "Coral Net",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(effects.Or(effects.OfColor("G"), effects.OfColor("W"))),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Coral Net — sacrifice this creature unless you discard a card",
					effects.OldB030SacrificeUnlessDiscard("Coral Net")),
			},
			Text: "At the beginning of your upkeep, sacrifice this creature unless you discard a card.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
