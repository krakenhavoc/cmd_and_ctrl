package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spirit Shackle — Enchantment — Aura {B}{B} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Whenever enchanted creature becomes tapped, put a -0/-2 counter on it."
//
// Insolence's "becomes tapped" watcher (a tap effect, a tap cost or an attack all
// count, CR 701.26a) with a -0/-2 counter on the creature that was tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddb770c1-a783-49c9-a36d-2434b8580743",
		Name:         "Spirit Shackle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Spirit Shackle — put a -0/-2 counter on it",
			Effect:    effects.OldB870SpiritShackleCounter,
		}},
	})
}
