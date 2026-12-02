package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Detainment Spell — Enchantment — Aura {W} (Time Spiral, S82 OLD gap batch
// d094, #5596):
//
//	"Enchant creature
//	 Enchanted creature's activated abilities can't be activated.
//	 {1}{W}: Attach this Aura to target creature."
//
// Arrest's activation bar, mana abilities included since the text carves none
// out (CR 602.5; game.CantActivate and CantActivateMana), and Stasis Cell's
// move for {1}{W}. Moving it to the creature it is already on is legal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b46526af-6b88-42c4-b317-4b499f151ff0",
		Name:         "Detainment Spell",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantActivate | game.CantActivateMana),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}: Attach this Aura to target creature.",
			Cost:    effects.ManaCost("{1}{W}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.AttachSourceToTarget,
		}},
	})
}
