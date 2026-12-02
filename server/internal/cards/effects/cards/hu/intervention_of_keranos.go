package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Intervention of Keranos — Sorcery, no mana cost (Face the Hydra / Battle the
// Horde boss-deck cards, tbth, #6479):
//
//	"At the beginning of combat this turn, Intervention of Keranos deals 3
//	 damage to each creature."
//
// A delayed trigger with the stated duration "this turn" (CR 603.7b): it fires at
// the beginning of each combat this turn and ends at cleanup. The damage is one
// simultaneous event from the spell as it last existed in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb2abcbf-2c80-4920-9420-205e16c5c0e8",
		Name:         "Intervention of Keranos",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3, Partial: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ScheduleDelayedTrigger{
				At:           game.StepBeginCombat,
				Label:        "Intervention of Keranos — 3 damage to each creature",
				EachThisTurn: true,
				Body:         effects.S82OldE005DamageEachCreature3,
			}.Apply(ctx)
		},
	})
}
