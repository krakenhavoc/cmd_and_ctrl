package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pirk, Heroic Captain — Legendary Creature — Human Pilot {1}{W}{U}, 2/2
// (Unknown Event playtest card, S82 GAP11 batch k018, seam S11-14):
//
//		"When Pirk enters, create a legendary Spacecraft token. It's a 2/2 with
//		 flying at 6+. Name it.
//		 Whenever you fully station a Spacecraft, draw a card. (A Spacecraft is
//		 fully stationed when you unlock its highest station number.)"
//
//	  - The token is defined by this text (Q18 (a), S8-36): a colorless
//	    legendary Spacecraft artifact token. By the owner's Q30 (a) reading
//	    (docs/rulings/un-readings.md, Q30) it has station (CR 702.184a) and
//	    "6+ | Flying" with a 2/2 power/toughness box (CR 721.2b), since a
//	    Spacecraft without station could never reach 6; "fully station" is
//	    reaching the highest {N+} on the Spacecraft.
//	  - "Name it" is a closed choice by the owner's answer to Q29 (a): a new
//	    name, "Spacecraft 1", "Spacecraft 2", ... (the first no permanent
//	    has), or the name of a legendary permanent you control (and then the
//	    legend rule applies, CR 704.5j). A name-setting effect (CR 612.8).
//	  - "Whenever you fully station a Spacecraft" watches EventFullyStationed
//	    (game/fully_stationed.go): charge counters you put on a Spacecraft
//	    took it from below its highest station number to at least it.
func init() {
	const oracle = "e8e2cd4d-c0b0-4a4f-bbc9-2d51c99ed5b7"
	spacecraft := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug:      "pirk-spacecraft",
		Card:      game.Card{Name: "Spacecraft", TypeLine: "Token Legendary Artifact — Spacecraft"},
		Text:      "Station (Tap another untapped creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 6+.)\n6+ | Flying\n2/2",
		Activated: effects.ActivatedShapes([]effects.ActivatedAbility{effects.Station()}),
		Static:    append(effects.SpacecraftAt(6, 2, 2), effects.ThresholdKeywords(6, "flying")),
	})
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Pirk, Heroic Captain",
		Completeness:    effects.CompletenessFull,
		Caveats:         []string{"Q30 reading: the Spacecraft token has station and becomes a 2/2 artifact creature with flying at 6 or more charge counters, and a Spacecraft is fully stationed when it reaches its highest station number."},
		CaveatIsReading: true,
		Purpose:         game.Purpose{Tokens: 1, Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Pirk, Heroic Captain — create a legendary Spacecraft token and name it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateToken{Controller: item.Controller, Template: spacecraft, N: 1, Then: ctx.ItemTail(pirkNameIt)}.Apply(ctx)
				}),
			effects.On(game.EventFullyStationed, pirkYouFullyStation,
				"Pirk, Heroic Captain — whenever you fully station a Spacecraft, draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}

// pirkNameIt is "name it", once the token has entered. An on-disk key: never
// renamed, never reused.
var pirkNameIt = effects.CardTail("then/pirk-heroic-captain-name", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		names := effects.NamesOfYourPermanents(ctx.Game, ctx.Controller(), id, func(c *game.Card) bool { return effects.IsLegendary(c) })
		if err := effects.NameTheToken(ctx.Game, ctx.Controller(), ctx.Source(), id,
			"Pirk, Heroic Captain — name the Spacecraft", effects.NewNameSpacecraft, names); err != nil {
			return err
		}
	}
	return nil
})

// pirkYouFullyStation is "you fully station a Spacecraft": the counters
// that reached its highest station number were put by Pirk's controller.
func pirkYouFullyStation(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Actor == source.Controller
}
