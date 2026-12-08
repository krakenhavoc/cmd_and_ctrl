package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Awestruck Cygnet — Creature — Bird Scout {W}, 2/1 (Alchemy: Bloomburrow;
// S82 GAP10 batch j002, seam S10-01, #6479):
//
//	"Starting intensity 0
//	 Whenever another creature you control with flying enters, if this
//	 creature is named Awestruck Cygnet, cards you own named Awestruck
//	 Cygnet intensify by 1.
//	 As long as this card's intensity is 3 or more, it has base power and
//	 toughness 4/4, has flying and vigilance, and is named Radiant Swan."
//
// The last sentence is the card's own in every zone (Spec.AllZonesSelf,
// game/all_zones_self.go): on the battlefield it is its statics on itself,
// elsewhere the card in a hand, a library, a graveyard, exile or on the stack
// is Radiant Swan, a 4/4 with flying and vigilance. So "cards you own named
// Awestruck Cygnet" no longer counts a Radiant Swan anywhere, and the trigger
// is an intervening "if" (CR 603.4) on the permanent's name, checked as it
// triggers and again as it resolves.
//
// No simplification.
func init() {
	const name = "Awestruck Cygnet"
	namedCygnet := func(c *game.Card) bool {
		n := c.Effective().Name
		if n == "" {
			n = c.Name
		}
		return n == name
	}
	effects.Register(effects.Spec{
		OracleID:          "8562a27c-f858-460c-a57e-2a45edb668b3",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		AllZonesSelf: &game.AllZonesSelf{
			Text:         "As long as this card's intensity is 3 or more, it has base power and toughness 4/4, has flying and vigilance, and is named Radiant Swan.",
			MinIntensity: 3,
			Name:         "Radiant Swan",
			Keywords:     []string{"flying", "vigilance"},
			SetsPT:       true,
			Power:        4,
			Toughness:    4,
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.AnotherFlierEnteredUnderYourControl(ev, source, lki, g) && namedCygnet(source)
			}, "Awestruck Cygnet — cards you own named Awestruck Cygnet intensify by 1",
				func(g *game.Game, item *game.StackItem) error {
					if c, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); ok && !namedCygnet(&c) {
						return nil
					}
					return effects.IntensifyOwnedNamed{Name: name, N: 1}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
