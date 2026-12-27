package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guilty Conscience — Enchantment — Aura {W} (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Enchant creature
//	 Whenever enchanted creature deals damage, this Aura deals that much damage
//	 to that creature."
//
// Backfire's recorded-amount trigger (OldD028GuiltyConscience): one for all
// the damage the enchanted creature deals at one time, to players and creatures,
// combat or not. The Aura is the source of the damage dealt back.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a1439ace-5880-4fb8-a321-ec8063e7ed0e",
		Name:         "Guilty Conscience",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.OldD028GuiltyConscience("Guilty Conscience — that much damage to that creature"),
		},
	})
}
