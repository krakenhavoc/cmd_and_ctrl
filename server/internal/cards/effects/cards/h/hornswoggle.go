package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hornswoggle — Instant {2}{U} (Rivals of Ixalan, #5531):
//
//	"Counter target creature spell. You create a Treasure token. (It's an
//	 artifact with "{T}, Sacrifice this token: Add one mana of any
//	 color.")"
//
// Essence Scatter followed by Spell Swindle's Treasure: a creature spell
// that can't be countered still pays out the Treasure, and a target that
// is gone by resolution makes the whole spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71b178bd-3b37-4de9-97a3-96e23d5444a4",
		Name:         "Hornswoggle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target creature spell", effects.Creature()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.CounterTheTargetSpell(item, ctx); err != nil {
				return err
			}
			return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
		},
	})
}
