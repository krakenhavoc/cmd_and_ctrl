package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stupefying Touch — Enchantment — Aura {1}{U} (Eternal Masters, S82 gap batch
// c011, #5542):
//
//	"Enchant creature
//	 When this Aura enters, draw a card.
//	 Enchanted creature's activated abilities can't be activated."
//
// Ice Cage's activation lock without the attack/block bar: both the
// non-mana and the mana activated abilities are barred, since the text names
// no exception (a "can't" beats a "can", CR 101.2). The draw is the Aura's own
// enters trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "566eafea-c8c2-43d6-b491-f20de276cdb6",
		Name:         "Stupefying Touch",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm, Draws: 1},
		Static:       []game.StaticAbility{effects.RestrictAttached(game.CantActivate | game.CantActivateMana)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stupefying Touch — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
