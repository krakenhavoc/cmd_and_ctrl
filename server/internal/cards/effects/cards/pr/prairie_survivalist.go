package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prairie Survivalist — Creature — Human Scout {1}{W}, 0/1 (Alchemy: Outlaws
// of Thunder Junction, S82 GAP7 f128, #6479):
//
//	"Flying
//	 At the beginning of combat on your turn, target creature you control
//	 perpetually gets +1/+0. Then choose a creature card in your hand. It
//	 perpetually gets +1/+0."
//
// The target is chosen as the trigger goes on the stack and re-checked as it
// resolves; with it gone the first sentence does nothing and the second still
// happens. The hand pick is a choice, hidden from the table, asked only when
// the hand holds a creature card.
//
// No simplification.
func init() {
	pick := effects.Gap7ChooseInHand("choose-cards/prairie-survivalist-pump",
		"Prairie Survivalist — choose a creature card in your hand; it perpetually gets +1/+0",
		effects.Gap7CreatureCard, effects.Gap7PerpetualMods("Prairie Survivalist", game.ModifyPTMod(1, 0)))
	effects.Register(effects.Spec{
		OracleID:        "e5991685-3bf0-48d4-9f11-8a21f2914c4f",
		Name:            "Prairie Survivalist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat("Prairie Survivalist — target creature you control perpetually gets +1/+0; then choose a creature card in your hand, it perpetually gets +1/+0",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if t, ok := effects.FirstLegalTarget(ctx); ok && t.Kind == game.TargetCard {
						if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(1, 0)); err != nil {
							return err
						}
					}
					return pick(g, item)
				}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
