package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Fangs — Enchantment — Aura {1}{G} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1 and has trample.
//	 When a creature with mana value 6 or greater enters, you may return this
//	 card from your graveyard to the battlefield attached to that creature."
//
// A +1/+1 and a trample grant on the host, and Dragon Breath's graveyard return
// (OldD027DragonAuraReturn).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0131d2ac-d677-45fd-9729-a5428139cb5b",
		Name:         "Dragon Fangs",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1), effects.GrantToAttached("trample")},
		Triggered:    []game.TriggeredAbility{effects.OldD027DragonAuraReturn("Dragon Fangs")},
	})
}
