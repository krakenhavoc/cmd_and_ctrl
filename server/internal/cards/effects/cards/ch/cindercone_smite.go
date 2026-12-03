package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cindercone Smite — Sorcery {R} (Alchemy: Bloomburrow):
//
//	"Cindercone Smite deals 2 damage to target creature. Then create a
//	 Treasure token if you weren't the starting player."
//
// The starting player is the seat that took the game's first turn
// (game.Game.StartingSeat). The Treasure is made after the damage whether or
// not the creature was still there to take it: the clause depends on the
// player, not on the damage (CR 608.2c), but a spell whose only target is gone
// does nothing at all (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea2662ce-36dd-44f4-8772-46daaae56b7a",
		Name:         "Cindercone Smite",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Tokens: 1, Targets: game.ForTargets(effects.DamageToTarget(0, 2))},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var target uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					target = t.ID
					break
				}
			}
			if target == uuid.Nil {
				return nil
			}
			if err := (effects.DealDamage{Source: item.SourceCardID, Target: target, Amount: 2}).Apply(ctx); err != nil {
				return err
			}
			g := ctx.Game
			if g.StartingSeat >= 0 && g.StartingSeat < len(g.Seats) && g.Seats[g.StartingSeat] != nil && g.Seats[g.StartingSeat].ID == ctx.Controller() {
				return nil
			}
			return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
		},
	})
}
