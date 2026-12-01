package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Deep Water — Enchantment {U}{U} (The Dark, #5638; S82 seam
// land-mana-type-replacement, #5458):
//
//	"{U}: Until end of turn, if you tap a land you control for mana, it
//	 produces {U} instead of any other type."
//
// A CR 614.1a replacement on the mana production of a land you control
// tapped for mana (CR 106.12, 106.12b), recorded as data until end of turn
// (game.LandsYouTapProduceTypeThisTurnForEffect): every mana of the
// production becomes {U}, the amount kept. "Type", not "color": colourless
// is one of the six types of mana (CR 106.1b), so a Wastes makes {U} too.
// The effect comes from the resolved ability (CR 611.2a), so it lasts the
// turn even if Deep Water leaves; a second activation adds nothing new. An
// opponent's lands, and mana from anything but a land's tap, are untouched.
// The auto-tap planner books each of your lands as the {U} it will make.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf9ef041-5396-4f18-8233-42d667db0888",
		Name:         "Deep Water",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}: Until end of turn, if you tap a land you control for mana, it produces {U} instead of any other type.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{U}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.LandsYouTapProduceTypeThisTurnForEffect(ctx.Source(), ctx.Controller(), "U",
					"Deep Water — lands you tap for mana produce {U} instead of any other type this turn")
				return nil
			},
		}},
	})
}
