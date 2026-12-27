package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ghitu Firebreathing — Enchantment — Aura {1}{R} (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"Flash
//	 Enchant creature
//	 {R}: Enchanted creature gets +1/+0 until end of turn.
//	 {R}: Return this Aura to its owner's hand."
//
// Flash is read off the printed list. The pump is the Aura's own ability on the
// creature it is attached to as it resolves (Briar Shield's shape), and the
// return is Agoraphobia's row.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "893cdd4f-0b22-4ddc-98a3-5d202564ffa5",
		Name:            "Ghitu Firebreathing",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerPump},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{R}: Enchanted creature gets +1/+0 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.ManaCost("{R}"),
				Effect:  effects.OldB774EnchantedCreatureGetsUntilEOT(1, 0, "Ghitu Firebreathing — +1/+0 until end of turn"),
			},
			{
				Label:   "{R}: Return this Aura to its owner's hand.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
				Cost:    effects.ManaCost("{R}"),
				Effect:  effects.Do(effects.Instruction(effects.StdB9ReturnThisToHand)),
			},
		},
	})
}
