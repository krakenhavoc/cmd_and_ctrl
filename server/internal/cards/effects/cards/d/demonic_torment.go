package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Demonic Torment — Enchantment — Aura {2}{B} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 Enchanted creature can't attack.
//	 Prevent all combat damage that would be dealt by enchanted creature."
//
// Pacifism's attack bar (it may still block) and Candletrap's prevention of
// the host's combat damage (CR 615.1a). Damage that is not combat damage is
// not prevented.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2172b724-9004-488e-88d3-a5fc48c50e41",
		Name:         "Demonic Torment",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.RestrictAttached(game.CantAttack)},
		Replacements: []game.ReplacementEffect{
			effects.OldB869PreventCombatDamageDealtByAttached("Demonic Torment — prevent all combat damage dealt by enchanted creature"),
		},
	})
}
