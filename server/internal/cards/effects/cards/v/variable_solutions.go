package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Variable Solutions — Sorcery {X}{G} (Alchemy: Secrets of Strixhaven, S82
// GAP7 f206, #6479):
//
//	"If X is 1, seek a basic land card and put it onto the battlefield
//	 tapped.
//	 If X is 2, each opponent sacrifices an artifact of their choice.
//	 If X is 3, conjure a random creature card with mana value X onto the
//	 battlefield.
//	 If X is 4 or more, you gain 2 life. Then do all of the above."
//
// With X of 4 or more the life comes first, then the seek, the edict and the
// conjure in printed order, the conjure's mana value being X itself. Each step
// waits for the one before it (an edict's choices, an entry's question). The
// seek is S7-03's; the creature comes from the C2 catalog (S7-17,
// game/random_catalog_card.go).
//
// No simplification.
// variableSolutionsConjure is "conjure a random creature card with mana value
// X onto the battlefield".
func variableSolutionsConjure(ctx *effects.Context) error {
	_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, effects.RandomCreatureWithManaValue(ctx.X()))
	return err
}

func init() {
	seek := effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() && c.HasSupertype("basic") }, Dest: game.ZoneBattlefield, Tapped: true}
	edict := effects.EachPlayerSacrifices{ExceptController: true, Match: effects.Artifact(), Label: "an artifact"}
	effects.Register(effects.Spec{
		OracleID:     "aa0ddcaa-3cf3-4c9f-bba9-20ad69caccda",
		Name:         "Variable Solutions",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: effects.ResolveSteps(
			effects.If{Cond: effects.CondXBetween{Min: 1, Max: 1}, Then: []effects.Applier{seek}},
			effects.If{Cond: effects.CondXBetween{Min: 2, Max: 2}, Then: []effects.Applier{edict}},
			effects.If{Cond: effects.CondXBetween{Min: 3, Max: 3}, Then: []effects.Applier{effects.Instruction(variableSolutionsConjure)}},
			effects.If{Cond: effects.CondXBetween{Min: 4}, Then: []effects.Applier{effects.GainLife{Amount: 2}, seek, edict, effects.Instruction(variableSolutionsConjure)}},
		),
	})
}
