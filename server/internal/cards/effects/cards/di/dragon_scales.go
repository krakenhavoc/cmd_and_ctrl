package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Scales — Enchantment — Aura {1}{W} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+2 and has vigilance.
//	 When a creature with mana value 6 or greater enters, you may return this
//	 card from your graveyard to the battlefield attached to that creature."
//
// A +1/+2 and a vigilance grant on the host, and Dragon Breath's graveyard
// return (OldD027DragonAuraReturn).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04628d92-bd5e-4aff-830d-7b302bd6459e",
		Name:         "Dragon Scales",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 2), effects.GrantToAttached("vigilance")},
		Triggered:    []game.TriggeredAbility{effects.OldD027DragonAuraReturn("Dragon Scales")},
	})
}
