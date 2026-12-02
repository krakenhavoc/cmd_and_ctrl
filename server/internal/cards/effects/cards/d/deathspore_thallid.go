package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deathspore Thallid — Creature — Zombie Fungus {1}{B}, 1/1 (Time Spiral, S82
// OLD gap batch d094, #5596):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token.
//	 Sacrifice a Saproling: Target creature gets -1/-1 until end of turn."
//
// Thallid Devourer's spore engine and Saproling row, with a sacrifice that
// shrinks a target creature instead of growing this one. The sacrifice is paid
// as the ability is activated; the target is judged again as it resolves
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3a2a6904-219a-4d16-b11a-1e0e2826814e",
		Name:         "Deathspore Thallid",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Deathspore Thallid")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label:   "Sacrifice a Saproling: Target creature gets -1/-1 until end of turn.",
				Purpose: effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, -1, -1)), game.AnswerSacOutlet|game.AnswerRemove),
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.OldD094TargetGetsMinusOneMinusOne("Deathspore Thallid"),
			},
		},
	})
}
