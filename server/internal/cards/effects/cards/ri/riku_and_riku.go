package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riku and Riku — Legendary Creature — Human Wizard {2}{R/G}{U}, 2/2 (Unknown
// Event, S82 gap7 f068, #6479):
//
//	"Double strike
//	 {U}{R}: Copy target instant or sorcery spell you control. Activate this
//	 ability only once.
//	 {G}{U}: Copy target creature spell you control. Activate this ability only
//	 once. (Copies of permanent spells enter the battlefield as tokens.)"
//
// Two activated abilities, each with the OnlyOnce bit (CR 602.5b: once for the
// object, so a Riku that leaves and returns may use each again). A copy is made
// by its activator and keeps the spell's targets (CR 707.10): the card doesn't
// say new ones may be chosen (CR 707.10c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d5f626b2-162f-4388-8f0c-93aa33ce390c",
		Name:            "Riku and Riku",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Activated: []effects.ActivatedAbility{
			{
				Label:    "{U}{R}: Copy target instant or sorcery spell you control. Activate this ability only once.",
				Cost:     effects.ManaCost("{U}{R}"),
				Targets:  effects.TargetInstantOrSorcerySpell("target instant or sorcery spell you control", effects.YouControl()),
				OnlyOnce: true,
				Effect:   effects.CopyTargetedSpellKeepingTargets,
			},
			{
				Label:    "{G}{U}: Copy target creature spell you control. Activate this ability only once.",
				Cost:     effects.ManaCost("{G}{U}"),
				Targets:  effects.TargetSpell("target creature spell you control", effects.Creature(), effects.YouControl()),
				OnlyOnce: true,
				Effect:   effects.CopyTargetedSpellKeepingTargets,
			},
		},
	})
}
