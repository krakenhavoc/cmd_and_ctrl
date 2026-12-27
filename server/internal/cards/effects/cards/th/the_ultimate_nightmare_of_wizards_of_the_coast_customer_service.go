package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Ultimate Nightmare of Wizards of the Coast® Customer Service —
// Sorcery {X}{Y}{Z}{R}{R} (Unglued):
//
//	"The Ultimate Nightmare of Wizards of the Coast® Customer Service
//	 deals X damage to each of Y target creatures and Z target players or
//	 planeswalkers."
//
// {Y} and {Z} are announced variables (CR 107.3p; game.ParsedCost.VarSlots),
// and each fixes the count of one target clause, so the engine takes the
// same choice in the other order (S82 seam S11-08,
// game/cost_variables.go): the caster announces X and chooses any
// number of target creatures and any number of target players or
// planeswalkers; Y and Z are those counts, each paid as generic mana and
// counted in the spell's mana value on the stack. Every legal (X, Y, Z)
// announcement is one such cast, at the same cost. Cast without paying its
// mana cost, Y and Z are 0 (CR 107.3b), so it may then target nothing.
// Each target still legal is dealt X damage at once (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:             "9adc9df1-bab0-4458-9453-7028f23693b8",
		Name:                 "The Ultimate Nightmare of Wizards of the Coast® Customer Service",
		Purpose:              game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness:         effects.CompletenessFull,
		VariableTargetCounts: true,
		XMatters:             true,
		Targets:              effects.UltimateNightmareTargets(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DealDamageToEachLegalTarget(ctx.X())(item, ctx)
		},
	})
}
