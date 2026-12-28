package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jareth, Leonine Titan — Legendary Creature — Cat Giant {3}{W}{W}{W}, 4/7
// (Commander 2017, S82 gap batch c009, #5533):
//
//	"Whenever Jareth blocks, it gets +7/+7 until end of turn.
//	 {W}: Jareth gains protection from the color of your choice until end of
//	 turn."
//
// Root Spider's block trigger (one per creature it blocks is not printed: it
// triggers once, CR 509.3a) with the pump, and Knight of Dawn's protection
// grant, the colour chosen as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "019aa6a6-7be8-4c3d-8f3e-4ccce2b9c3d3",
		Name:         "Jareth, Leonine Titan",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, "Jareth — gets +7/+7 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: 7, Toughness: 7, Label: "Jareth — +7/+7"}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: Jareth gains protection from the color of your choice until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{W}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				effects.ChooseProtectionColorFor(ctx, ctx.Controller(), item.SourceCardID, "Jareth",
					"Jareth — choose a color to gain protection from")
				return nil
			},
		}},
	})
}
