package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Wings — Enchantment — Aura {1}{U} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Enchant creature
//	 Enchanted creature has flying.
//	 Cycling {1}{U}
//	 When a creature with mana value 6 or greater enters, you may return this
//	 card from your graveyard to the battlefield attached to that creature."
//
// A flying grant on the host, cycling, and Dragon Breath's graveyard return
// (OldD027DragonAuraReturn).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85271333-af96-447a-8a16-9fadf0eaedb2",
		Name:         "Dragon Wings",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("flying")},
		Activated:    []effects.ActivatedAbility{effects.Cycling("{1}{U}")},
		Triggered:    []game.TriggeredAbility{effects.OldD027DragonAuraReturn("Dragon Wings")},
	})
}
