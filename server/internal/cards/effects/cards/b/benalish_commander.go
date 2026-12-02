package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Benalish Commander — Creature — Human Soldier {3}{W}, */* (Time Spiral,
// #5595, S82 gap batch d081):
//
//	"Benalish Commander's power and toughness are each equal to the number of
//	 Soldiers you control.
//	 Suspend X—{X}{W}{W}. X can't be 0.
//	 Whenever a time counter is removed from this card while it's exiled,
//	 create a 1/1 white Soldier creature token."
//
// The characteristic-defining ability (CR 604.3) counts the Soldier
// permanents its controller controls, itself included once it is on the
// battlefield (Rusting Golem's CDA shape). Suspend X is SuspendX (Aeon
// Chronicler); the token trigger works from exile and fires once per time
// counter removed, so the countdown makes a Soldier each upkeep, the last
// tick's included, beside the free cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "3a1e85fe-7064-4df7-bc3b-24131cd15d06",
		Name:           "Benalish Commander",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.SuspendX("{X}{W}{W}")},
		Purpose:        game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{{
			Label:     "Benalish Commander's power and toughness are each equal to the number of Soldiers you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.BattlefieldCardsForEffect() {
					if p.Controller == source.Controller && p.HasSubtypeWord("Soldier") {
						n++
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverACounterIsRemovedFromThis(game.CounterTime,
				"Benalish Commander — create a 1/1 white Soldier creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: 1}), game.ZoneExile),
		},
	})
}
