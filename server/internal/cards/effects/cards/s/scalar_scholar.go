package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scalar Scholar — Creature — Salamander Wizard {G}{U}, 2/2 (Alchemy:
// Strixhaven, S82 GAP7 f131, #6479):
//
//	"Increment
//	 When this creature enters, each card you own with {X} in its mana cost
//	 perpetually gains 'This spell costs {1} less to cast.'"
//
// Increment is Berta's keyword trigger. The ETB gives every card the
// controller owns, in any zone, whose mana cost has {X} the granted
// ability (S7-04): a bundle this card registers whose one self cost
// modifier (game.SelfCostModifiersFor reads it off the card's perpetual
// changes) takes {1} off the card wherever it is cast from, once for every
// time it was granted, since each grant is its own ability.
//
// No simplification.
func init() {
	const grant = "scalar-scholar/costs-one-less"
	effects.Register(effects.Spec{
		OracleID:        "c87e6bee-5e27-45e5-b59e-72e0343f7e3d",
		Name:            "Scalar Scholar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.KeywordIncrement},
		ReadsManaSpent:  game.ReadsYourCasts,
		Grants:          []effects.AbilityGrant{effects.Gap7SpellCostGrant(grant, 1, true)},
		Triggered: []game.TriggeredAbility{
			effects.Increment(),
			effects.WhenThisEnters("Scalar Scholar — each card you own with {X} in its mana cost perpetually gains \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					for _, id := range effects.Gap7CardsYouOwnWithXInCost(ctx.Game, ctx.Controller()) {
						if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(grant)); err != nil {
							return err
						}
					}
					return nil
				}))),
		},
	})
}
