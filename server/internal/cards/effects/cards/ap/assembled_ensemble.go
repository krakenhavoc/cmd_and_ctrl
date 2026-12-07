package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Assembled Ensemble — Artifact Creature — Clown Robot Bard {4}{W}, */6
// (Unfinity, S82 seam S8-22, GAP8 batch g037, #6479):
//
//	"Vigilance
//	 Assembled Ensemble's power is equal to the number of Robots you control.
//	 Whenever you cast a spell with an artifact creature in its art, create a
//	 1/1 white Clown Robot artifact creature token."
//
// The power is a characteristic-defining ability (CR 604.3, layer 7a) counted
// as the layers run: every permanent you control with the Robot subtype,
// itself included, the type a word of its text (CR 612.2). Squelching
// Leeches' shape.
//
// "An artifact creature in its art" is read from Scryfall Tagger, the source
// the owner chose for art contents (Q15 (b)): Tagger has no artifact-creature
// tag, so the GAP8 plan (S8-22) reads it as the robot or construct tags, and
// a spell triggers when its printed artwork is in either list. A spell whose
// artwork Tagger has not tagged, a copy, a face-down spell and a card with no
// printing show nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6c3caa64-ff51-4adb-9c9f-06b80a28d169",
		Name:            "Assembled Ensemble",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{{
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			Label:     "Assembled Ensemble's power is equal to the number of Robots you control.",
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				robot := source.TextSubtype("Robot")
				c.Power = effects.CountControlled(g, source.Controller, func(p game.Card) bool { return p.HasSubtype(robot) })
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ArtShowsAny("construct", "robot"),
				"Assembled Ensemble — create a 1/1 white Clown Robot artifact creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: 1})),
		},
	})
}
