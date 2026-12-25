package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aggravated Assault — Enchantment {2}{R}:
//
//	"{3}{R}{R}: Untap all creatures you control. After this main
//	 phase, there is an additional combat phase followed by an
//	 additional main phase. Activate only as a sorcery."
//
// The Relentless Assault shape on a repeatable ability (ADR 0059
// sub-PR 2b, #753). Sorcery timing means it resolves in a main phase,
// so the anchor always holds; activating it again in the added main
// phase adds another combat and main after THAT one, which is what
// the card does.
//
// #8300: the row declares its added combat and that every creature its
// controller controls, untapped by it, can attack there, so the bot
// prices the activation by those attacks. The declaration only says so.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20129459-a386-41eb-899d-1aede3427300",
		Name:         "Aggravated Assault",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{3}{R}{R}: Untap all creatures you control. After this main phase, there is an additional combat phase followed by an additional main phase.",
			Cost:         effects.ManaCost("{3}{R}{R}"),
			SorcerySpeed: true,
			Purpose:      game.Purpose{ExtraCombat: 1, ExtraCombatAttackers: game.ExtraCombatUntapped},
			Effect:       effects.Do(effects.UntapAllCreaturesYouControl{}, effects.ExtraCombatAndMainAfterThisMain()),
		}},
	})
}
