package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Savage Thallid — Creature — Fungus {3}{G}{G}, 5/2 (Time Spiral, #5596):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token.
//	 Sacrifice a Saproling: Regenerate target Fungus."
//
// Thallid's spore engine, and the Saproling sacrifice outlet (Thallid
// Devourer's) pointed at Black Poplar Shaman's regeneration of a Fungus: the
// shield is put on the target as the ability resolves (CR 701.19a), and the
// Savage Thallid is a Fungus and may target itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "309a57cb-cc08-4892-bc63-c424ca9c5b43",
		Name:         "Savage Thallid",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Savage Thallid")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label:   "Sacrifice a Saproling: Regenerate target Fungus.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive | game.AnswerSacOutlet},
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Targets: effects.TargetPermanent("target Fungus", effects.HasSubtype("Fungus")),
				Effect:  effects.RegenerateTheTargetPermanent,
			},
		},
	})
}
