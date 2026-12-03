package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Minthara of the Absolute — Legendary Creature — Elf Cleric {2}{W}{B}, 2/4
// (Alchemy Horizons: Baldur's Gate; S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 0
//	 Creatures you control get +X/+0, where X is Minthara of the
//	 Absolute's intensity.
//	 Whenever one or more permanents you control leave the battlefield,
//	 cards you own named Minthara of the Absolute intensify by 1. This
//	 ability triggers only once each turn."
//
// Intensity is seam S7-14 (game/intensity.go). The anthem is a layer 7c
// static read off Minthara's intensity. The leave trigger is Oni-Cult
// Anvil's batch trigger (OncePerBatch, CR 603.2c) over permanents you
// controlled as they left (last-known information, CR 603.10a: Minthara
// sees itself leave), held to once each turn; it intensifies every
// Minthara you own in every zone.
//
// No simplification.
func init() {
	const name = "Minthara of the Absolute"
	effects.Register(effects.Spec{
		OracleID:          "587fb8c0-ba33-4c5e-9ab3-dc75eb30da5f",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Static: []game.StaticAbility{
			effects.IntensityAnthem("Creatures you control get +X/+0, where X is Minthara of the Absolute's intensity.",
				func(*game.Card, *game.Card) bool { return true }),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.On(game.EventLTB,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if ev.Kind != game.EventLTB {
						return false
					}
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && effects.LeftUnderControlOf(ev, c) == source.Controller
				},
				name+" — cards you own named Minthara of the Absolute intensify by 1",
				effects.Do(effects.IntensifyOwnedNamed{Name: name, N: 1})))),
		},
	})
}
