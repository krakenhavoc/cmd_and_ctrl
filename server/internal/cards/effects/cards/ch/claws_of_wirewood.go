package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Claws of Wirewood — Sorcery {3}{G} (Scourge, S82 older-set gap d026, #5608):
//
//	"Claws of Wirewood deals 3 damage to each creature with flying and each
//	 player.
//	 Cycling {2}"
//
// Flamebreak's damage to every creature matching a predicate and every
// player, the predicate here "has flying" read through the layered view; the
// damage is one batch.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ef6ec4a-bbd2-487f-98c2-c0e78aebb550",
		Name:         "Claws of Wirewood",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3, Partial: true, OnlyKeyword: "flying"}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.And(effects.Creature(), effects.HasKeyword("flying")), 3, effects.RecipientThen{})
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
