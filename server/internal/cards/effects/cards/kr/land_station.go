package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Land Station — {1}{G} Artifact — Spacecraft (Unfinity, S7-30/#6479):
//
//	"When this Spacecraft enters, reveal a basic land card from outside
//	 the game and put it into your hand. (remembering that the nearest
//	 land station may be behind you).
//	 Station (Tap another creature you control: Put charge counters equal
//	 to its power on this Spacecraft. Station only as a sorcery. It's an
//	 artifact creature at 10+.)
//	 10+ | Flying
//	 This creature gets +1/+1 for each basic land you control."
//
// "From outside the game" is the sideboard (ADR 0191): a required, revealed
// pick of a basic land card, keyed so a table waiting on it is a restore
// point. Both lines of the 10+ band are live only from ten charge counters
// (CR 721.2a): the creature body is the ordinary Spacecraft's (printed
// 0/0), flying a layer-6 grant, and the buff a layer-7c static counting the
// controller's basic lands as the layers see them.
//
// No simplification.
func init() {
	gate := effects.AtChargeCounters(10)
	flying := effects.B16GrantKeywords(effects.SelfOnly, "flying")
	flying.ActiveWhen = gate
	effects.Register(effects.Spec{
		OracleID:     "7615157b-af2a-41b9-801e-aca56c485ebd",
		Name:         "Land Station",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Station()},
		Static: append(effects.SpacecraftAt(10, 0, 0), flying, game.StaticAbility{
			Label:      "10+ — This creature gets +1/+1 for each basic land you control.",
			Layer:      game.Layer7PT,
			SubLayer:   game.SubLayer7C_Modify,
			ActiveWhen: gate,
			AppliesTo:  effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := landStationBasicLands(g, source)
				c.Power += n
				c.Toughness += n
			},
		}),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Land Station — reveal a basic land card from outside the game and put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.TakeFromOutside{
						Pick:     landStationTake,
						Question: "Land Station — reveal a basic land card from outside the game and put it into your hand",
						Required: true,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// landStationTake is the keyed pick (#4256): a basic land card, revealed.
var landStationTake = effects.RegisterOutsideTake("choose-cards/land-station-take", effects.IsBasicLand, true)

// landStationBasicLands counts the basic lands source's controller
// controls. It runs inside a layer recompute, so it walks the live
// battlefield and reads each permanent's types as settled by layer 4.
func landStationBasicLands(g *game.Game, source *game.Card) int {
	n := 0
	for i := range g.Battlefield.Cards {
		other := &g.Battlefield.Cards[i]
		if other.Controller == source.Controller && effects.IsBasicLand(*other) {
			n++
		}
	}
	return n
}
