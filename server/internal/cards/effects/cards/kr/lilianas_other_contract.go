package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Liliana's Other Contract // Liliana's Undead Minion (Mystery Booster 2 playtest
// card, S82 gap batch d135, #5465), a transforming enchantment whose back face is
// a planeswalker.
//
// Front face, Enchantment {4}{B}:
//
//	"When Liliana's Other Contract enters the battlefield, you draw three cards
//	 and you lose 3 life.
//	 If you would lose the game, instead exile Liliana's Other Contract, then
//	 return it to the battlefield transformed under your control."
//
// Back face, Legendary Planeswalker — You, loyalty 5:
//
//	"You can't lose the game.
//	 +1: Each opponent loses 1 life.
//	 −4: Destroy target creature."
//
// The loss replacement is a game-action replacement (CR 614.1a, game/
// game_action_replacements.go): the permanent is exiled and returned through the
// ordinary exile-and-return verb (CR 712.14a), so it comes back as a new object on
// its back face. "You can't lose the game" is the back face's end-of-game gate
// (CR 104.3b), so the loss the state-based check finds again is stopped. The back
// face registers under "<oracle_id>#1" (game.CatalogKey).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     lilianasOtherContractOracle,
		Name:         "Liliana's Other Contract",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Liliana's Other Contract — you draw three cards and you lose 3 life",
				effects.Do(effects.DrawCards{N: 3}, effects.GainLife{Amount: -3})),
		},
		GameActionReplacements: []game.GameActionReplacement{
			{Kind: game.ReplaceLoseGameExileReturnTransformed},
		},
	})

	effects.Register(effects.Spec{
		OracleID:        lilianasOtherContractOracle + "#1",
		Name:            "Liliana's Undead Minion",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 5,
		GameEndGates:    []game.GameEndGate{{Scope: game.GateYou, CantLose: true}},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Each opponent loses 1 life.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.EachOpponentLosesLife{N: 1}),
			},
			{
				Label:   "−4: Destroy target creature.",
				Cost:    effects.LoyaltyCost(-4),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyTheTargetPermanent(item, effects.NewContext(g, item))
				},
				Purpose: game.Purpose{DestroysTarget: true},
			},
		},
	})
}

// lilianasOtherContractOracle is shared by both faces.
const lilianasOtherContractOracle = "150be0e9-a65f-4209-bdea-8cf4c691d217"
