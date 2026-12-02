package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Shadow — Enchantment — Aura {1}{B} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+0 and has fear. (It can't be blocked except
//	 by artifact creatures and/or black creatures.)
//	 When a creature with mana value 6 or greater enters, you may return this
//	 card from your graveyard to the battlefield attached to that creature."
//
// A +1/+0 and a fear grant on the host, and Dragon Breath's graveyard return
// (OldD027DragonAuraReturn).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c9708a12-96b5-43c1-ac2d-d6dc6b03beb7",
		Name:         "Dragon Shadow",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0), effects.GrantToAttached("fear")},
		Triggered:    []game.TriggeredAbility{effects.OldD027DragonAuraReturn("Dragon Shadow")},
	})
}
