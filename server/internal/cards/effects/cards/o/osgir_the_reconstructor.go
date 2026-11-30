package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Osgir, the Reconstructor — Legendary Creature — Giant Artificer
// {2}{R}{W}, 4/4 (Commander 2021, #5504):
//
//	"Vigilance
//	 {1}, Sacrifice an artifact: Target creature you control gets +2/+0
//	 until end of turn.
//	 {X}, {T}, Exile an artifact card with mana value X from your
//	 graveyard: Create two tokens that are copies of the exiled card.
//	 Activate only as a sorcery."
//
// The second ability's X is announced with the card it exiles (#5458,
// S82, game.ExileCost.ManaValueX): the card named must have mana value X
// (CR 202.3), so the engine reads X off it and the {X} is paid at that
// value (CR 107.3a, 602.2b). The copies are of the card as it is in
// exile (CR 707.2), read through the cost's record (ctx.Exiled()).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "add020f8-a6ae-4ce1-8d4e-f48f3fd14767",
		Name:            "Osgir, the Reconstructor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Sacrifice an artifact: Target creature you control gets +2/+0 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0)),
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeN(1, "an artifact", effects.Artifact())),
			Targets: effects.TargetCreatureYouControl(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.VsPumpTheTarget(effects.NewContext(g, item), 2, 0, "Osgir, the Reconstructor — +2/+0")
			},
		}, {
			Label:        "{X}, {T}, Exile an artifact card with mana value X from your graveyard: Create two tokens that are copies of the exiled card. Activate only as a sorcery.",
			Purpose:      game.Purpose{Tokens: 2},
			SorcerySpeed: true,
			Cost: effects.Plus(effects.ManaCost("{X}"), effects.TapCost(),
				effects.ExileCardWithManaValueXFromGraveyard("an artifact card with mana value X", effects.IsArtifactCard)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				exiled := ctx.Exiled()
				if len(exiled) == 0 {
					return nil
				}
				return effects.CreateTokenCopy{Controller: item.Controller, Copy: exiled[0], N: 2}.Apply(ctx)
			},
		}},
	})
}
