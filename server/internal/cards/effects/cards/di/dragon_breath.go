package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Breath — Enchantment — Aura {1}{R} (Battlebond, S82 older-set gap c008, #5529):
//
//	"Enchant creature
//	 Enchanted creature has haste.
//	 {R}: Enchanted creature gets +1/+0 until end of turn.
//	 When a creature with mana value 6 or greater enters, you may return this card
//	 from your graveyard to the battlefield attached to that creature."
//
// Keldon Mantle's firebreathing on the Aura's own ability, a haste grant to the
// host, and Smoke Shroud's graveyard recursion: the trigger watches from the
// graveyard only (CR 113.6) and fires for ANY creature with mana value 6 or
// greater entering, whoever controls it (the mana value is read as it stands on
// the battlefield). The Aura returns only if it can legally enchant that creature
// (CR 303.4), attached to it as it enters.
//
// No simplification.
func init() {
	trigger := effects.Optional(effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.ManaValue() >= 6 && effects.OnBattlefield(g, ev.CardID)
	}, "Dragon Breath — you may return this card from your graveyard to the battlefield attached to that creature",
		effects.SmokeShroudReturn), "Dragon Breath — return it attached to that creature?")
	trigger.Zones = []game.ZoneKind{game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:     "3535daf2-7dce-4fda-92ce-ad2a1ee95197",
		Name:         "Dragon Breath",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("haste")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: Enchanted creature gets +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.S82OldB399PumpEnchanted("Dragon Breath", 1, 0),
		}},
		Triggered: []game.TriggeredAbility{trigger},
	})
}
