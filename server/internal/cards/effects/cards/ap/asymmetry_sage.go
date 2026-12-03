package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Asymmetry Sage — Creature — Human Wizard {U}, 0/2 (Alchemy: Edge of
// Eternities, S82 GAP7 f095, #6479):
//
//	"Flying
//	 Magecraft — Whenever you cast or copy an instant or sorcery spell,
//	 target creature you control has base power 3 until end of turn."
//
// Magecraft's trigger with a target chosen as it goes on the stack; the
// effect sets the base power in layer 7b (CR 613.4b) until end of turn, so
// counters and pumps still add to it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fbf48312-c94c-4024-a391-fc4e8f6b4638",
		Name:            "Asymmetry Sage",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Magecraft("Asymmetry Sage — target creature you control has base power 3 until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.UntilEndOfTurn(ctx, id, nil, "Asymmetry Sage — base power 3", game.SetBasePowerMod(3))
					}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
