package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Infected Vermin — Creature — Rat {2}{B}, 1/1 (Odyssey, S82 gap batch d015,
// #5613):
//
//	"{2}{B}: This creature deals 1 damage to each creature and each player.
//	 Threshold — {3}{B}: This creature deals 3 damage to each creature and each
//	 player. Activate only if there are seven or more cards in your graveyard."
//
// Whirling Catapult's damage to each creature and each player, dealt as one
// damage instance by the Vermin, which is itself one of the creatures hit. The
// threshold row is the same body at 3, gated by an activation condition at
// seven cards (CR 602.5b).
//
// No simplification.
func init() {
	row := func(label, mana string, n int) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   label,
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: n}},
			Cost:    effects.ManaCost(mana),
			Effect:  effects.ThisDealsDamageToEachCreatureMatchingAndEachPlayer(effects.Creature(), n),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "448396b8-b691-457a-8569-1282c3fca65a",
		Name:         "Infected Vermin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			row("{2}{B}: This creature deals 1 damage to each creature and each player.", "{2}{B}", 1),
			effects.OldD015ThresholdRow(row("{3}{B}: This creature deals 3 damage to each creature and each player.", "{3}{B}", 3)),
		},
	})
}
