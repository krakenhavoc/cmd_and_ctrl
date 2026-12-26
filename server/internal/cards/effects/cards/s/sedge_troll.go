package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sedge Troll — Creature — Troll {2}{R}, 2/2 (Limited Edition Alpha, S82 OLD
// batch 903, #5642):
//
//	"This creature gets +1/+1 as long as you control a Swamp.
//	 {B}: Regenerate this creature."
//
// Mire Kavu's layer 7c bonus while its controller controls a Swamp (the land
// type, so a nonbasic Swamp counts), and River Boa's regeneration (CR 701.19)
// for {B}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a6a43190-cca2-4f07-afe9-8af681d777da",
		Name:         "Sedge Troll",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "This creature gets +1/+1 as long as you control a Swamp.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfWhileYouControlA(effects.Subtype("Swamp")),
			Apply:     effects.PumpBy(1, 1),
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}: Regenerate this creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{B}"),
			Effect:  effects.RegenerateThisSource,
		}},
	})
}
