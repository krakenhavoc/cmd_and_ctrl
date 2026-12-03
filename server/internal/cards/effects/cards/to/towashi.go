package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Towashi — Plane — Kamigawa (March of the Machine Commander, S82 gap7
// f004, #6479):
//
//	"Modified creatures you control have trample and "Whenever this
//	 creature deals combat damage to a player or planeswalker, draw a
//	 card." (Equipment, Auras you control, and counters are
//	 modifications.)
//	 Whenever chaos ensues, distribute three +1/+1 counters among one, two,
//	 or three target creatures you control."
//
// A plane (ADR 0216 §6). The static is a layer-6 trample grant and a
// granted catalog bundle (ADR 0093) over the planar controller's modified
// creatures (CR 700.9), read from the command zone while the plane is face
// up (CR 901.7); the draw is the creature's own trigger, so its controller
// draws. The chaos ability (CR 311.7) divides three counters among one to
// three targets as it goes on the stack (CR 601.2d), each getting at least
// one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0c1cb8e2-8ed4-4a0e-926b-4df5466c607c",
		Name:         "Towashi",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: towashiDraw,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayerOrPlaneswalker,
					"Towashi — this creature dealt combat damage: draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "Whenever this creature deals combat damage to a player or planeswalker, draw a card.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.KeywordGrant(towashiModifiedYouControl, "trample"), "Modified creatures you control have trample."),
			effects.GrantAbilities(towashiModifiedYouControl, towashiDraw),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Towashi — distribute three +1/+1 counters among one, two, or three target creatures you control",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutDividedCounters(effects.NewContext(g, item), game.CounterPlusOne)
				}),
				effects.TargetCreature("one, two, or three target creatures you control", effects.YouControl()).WithCount(1, 3).Dividing(effects.Divide(3))),
		},
	})
}

// towashiDraw is the granted bundle's key. An on-disk key.
const towashiDraw = "towashi/combat-damage-draw"

// towashiModifiedYouControl is "modified creatures you control" (CR 700.9).
func towashiModifiedYouControl(target *game.Card, g *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.Controller == source.Controller && effects.B07IsModified(g, *target)
}
