package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Molten Disaster — Sorcery {X}{R}{R} (Commander 2013, S82 gap batch c016,
// #5560):
//
//	"Kicker {R} (You may pay an additional {R} as you cast this spell.)
//	 If this spell was kicked, it has split second. (As long as this spell is
//	 on the stack, players can't cast spells or activate abilities that aren't
//	 mana abilities.)
//	 Molten Disaster deals X damage to each creature without flying and each
//	 player."
//
// Flamebreak's batch over the creatures without flying (read post-layer as it
// resolves) and every player still in the game, for X. The kicked split second
// is the engine's spell-own fact (Spec.SplitSecondIfKicked): it is stamped on
// the spell as it is cast, once the kicker choice is known (CR 702.61a), so
// nobody can respond from the first instant; an unkicked cast has none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "21390513-1ed0-48f2-a7fa-020da8f803c0",
		Name:                "Molten Disaster",
		Completeness:        effects.CompletenessFull,
		XMatters:            true,
		OptionalCosts:       []game.AdditionalCost{effects.Kicker("{R}")},
		SplitSecondIfKicked: true,
		// ADR 0126 §6: a creature with flying is spared.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true, Partial: true, SparesKeyword: "flying"}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.And(effects.Creature(), effects.WithoutKeyword("flying")), ctx.X(), effects.RecipientThen{})
		},
	})
}
