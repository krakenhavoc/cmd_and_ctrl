package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Teysa of the Ghost Council — Legendary Creature — Spirit Advisor
// {2}{W}{B}, 0/5 (Alchemy: Outlaws of Thunder Junction; S82 GAP7 batch
// f189, #6479):
//
//	"Starting intensity 0
//	 When Teysa enters, create a 1/1 white and black Spirit creature token
//	 with flying. Teysa intensifies by 1.
//	 Spirits you control get +X/+0, where X is Teysa's intensity.
//	 At the beginning of your end step, you may exile Teysa. If you do, at
//	 the beginning of your next upkeep, return Teysa to the battlefield
//	 under its owner's control and it gains haste."
//
// Intensity is seam S7-14 (game/intensity.go). Teysa intensifies only
// while it is still the permanent that entered (CR 400.7). The anthem is
// a layer 7c static over Spirits you control (Teysa is one) read off its
// intensity. The end-step exile is Obzedat, Ghost Council's: a "you may",
// only for the same Teysa, returned at the beginning of your next upkeep
// with haste, keeping its intensity, which is the card's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "65213e52-3f49-42d9-92b2-a97b3943d6c7",
		Name:              "Teysa of the Ghost Council",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Static: []game.StaticAbility{
			effects.IntensityAnthem("Spirits you control get +X/+0, where X is Teysa's intensity.",
				func(target, source *game.Card) bool { return target.HasSubtype(source.TextSubtype("Spirit")) }),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Teysa — create a 1/1 white and black Spirit creature token with flying; Teysa intensifies by 1",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white and black Spirit with flying"), N: 1}, effects.IntensifySelf{N: 1})),
			effects.Optional(effects.AtYourEndStep("Teysa — you may exile it; return it at the beginning of your next upkeep with haste",
				effects.F188ExileUntilYourNextUpkeep), "Teysa — exile it until your next upkeep?"),
		},
	})
}
