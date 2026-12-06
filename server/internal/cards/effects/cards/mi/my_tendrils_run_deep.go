package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Tendrils Run Deep — Ongoing Scheme (Duskmourn Commander, GAP7 batch
// f216, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 You may play an additional land on each of your turns.
//	 At the beginning of your end step, if you control six or more lands,
//	 draw two cards, then abandon this scheme."
//
// The extra land play is the printed AdditionalLandPlays, counted from a
// face-up scheme for its controller (CR 314.4, 314.5). The end-step
// ability has an intervening "if" (CR 603.4): it triggers only with six or
// more lands and checks again as it resolves.
//
// No simplification.
func init() {
	const name = "My Tendrils Run Deep"
	sixLands := effects.CondBoard{Name: "you control six or more lands", Test: func(ctx *effects.Context) bool {
		return effects.B02CountLandsControlledBy(ctx.Game, ctx.Controller()) >= 6
	}}
	effects.Register(effects.Spec{
		OracleID:            "62c6eec8-f463-444e-a468-8b89760bcac5",
		Name:                name,
		Completeness:        effects.CompletenessFull,
		AdditionalLandPlays: 1,
		Purpose:             game.Purpose{ExtraLandDrops: 1, Draws: 2},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(sixLands, effects.AtYourEndStep(name+" — if you control six or more lands, draw two cards, then abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					if err := (effects.DrawCards{N: 2}).Apply(effects.NewContext(g, item)); err != nil {
						return err
					}
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
	})
}
