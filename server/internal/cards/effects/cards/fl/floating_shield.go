package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Floating Shield — Enchantment — Aura {2}{W} (Torment, S82 gap d003, #5612):
//
//	"Enchant creature
//	 As this Aura enters, choose a color.
//	 Enchanted creature has protection from the chosen color. This effect doesn't
//	 remove this Aura.
//	 Sacrifice this Aura: Target creature gains protection from the chosen color
//	 until end of turn."
//
// Flickering Ward's as-enters color and its protection that spares this Aura (CR
// 702.16n); the sacrifice ability reads the color the Aura last had on the
// battlefield (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "332716fb-cc1c-4a6f-b7d4-bd7f13cfa438",
		Name:         "Floating Shield",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForProtection, "Floating Shield"),
		Static:       []game.StaticAbility{effects.ProtectionFromChosenColorSparingThisAura()},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Target creature gains protection from the chosen color until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.S82OldD003ProtectionFromTheChosenColor,
		}},
	})
}
