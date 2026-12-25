package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volcanic Spray — Sorcery {1}{R} (Odyssey, #5613):
//
//	"Volcanic Spray deals 1 damage to each creature without flying and each player.
//	 Flashback {1}{R} (You may cast this card from your graveyard for its flashback
//	 cost. Then exile it.)"
//
// Fault Line's sweep with a fixed 1 (creatures without flying, then every player,
// the caster included, as one batch), cast from the graveyard through the shared
// Flashback.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "dcf3cd72-3c3d-4847-83be-105966b0cd6a",
		Name:             "Volcanic Spray",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true, SparesKeyword: "flying"}},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{1}{R}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 1, effects.RecipientThen{})
		},
	})
}
