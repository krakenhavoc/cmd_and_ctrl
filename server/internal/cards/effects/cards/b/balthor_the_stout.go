package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Balthor the Stout — Legendary Creature — Dwarf Barbarian {1}{R}{R}, 2/2
// (Torment, S82 gap d001, #5612):
//
//	"Other Barbarian creatures get +1/+1.
//	 {R}: Another target Barbarian creature gets +1/+0 until end of turn."
//
// Lord of Atlantis' symmetrical tribal anthem (every Barbarian, whoever
// controls it) and Baron Sengir's "another target <type>" clause.
//
// No simplification.
func init() {
	barbarians := effects.TribeFilter{Tribes: []string{"Barbarian"}, Others: true}
	effects.Register(effects.Spec{
		OracleID:     "23669721-fe9e-49d7-9504-ae6164de723a",
		Name:         "Balthor the Stout",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(barbarians, 1, 1),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: Another target Barbarian creature gets +1/+0 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 0)),
			Cost:    effects.ManaCost("{R}"),
			Targets: effects.Another(effects.TargetCreature("another target Barbarian creature", effects.HasSubtype("Barbarian"))),
			Effect:  effects.BoostFirstTargetB830("Balthor the Stout", 1, 0),
		}},
	})
}
