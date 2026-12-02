package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Neurok Transmuter — Creature — Human Wizard {2}{U}, 2/2 (Darksteel, S82 OLD gap
// batch d066, #5605):
//
//	"{U}: Target creature becomes an artifact in addition to its other types
//	 until end of turn.
//	 {U}: Until end of turn, target artifact creature becomes blue and isn't an
//	 artifact."
//
// Myr Landshaper's type addition aimed at a creature, and its mirror: one layer-4
// record per resolution that sets the colour (layer 5) and removes the Artifact
// type, pinned to the object until end of turn (CR 611.2a, 400.7). Both are
// re-checked against their target clause as they resolve.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "08a64b22-49da-415e-98ce-e1a61d3dfff3",
		Name:         "Neurok Transmuter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{U}: Target creature becomes an artifact in addition to its other types until end of turn.",
				Cost:    effects.ManaCost("{U}"),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.UntilEndOfTurn(ctx, id, nil, "Neurok Transmuter — becomes an artifact", game.AddTypesMod("Artifact"))
				},
			},
			{
				Label:   "{U}: Until end of turn, target artifact creature becomes blue and isn't an artifact.",
				Cost:    effects.ManaCost("{U}"),
				Targets: effects.TargetCreature("target artifact creature", effects.Artifact()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.UntilEndOfTurn(ctx, id, nil, "Neurok Transmuter — becomes blue and isn't an artifact",
						game.SetColorsMod(ctx.TextColor("U")), game.RemoveTypesMod("Artifact"))
				},
			},
		},
	})
}
