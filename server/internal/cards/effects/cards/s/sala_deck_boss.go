package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sala, Deck Boss — Legendary Creature — Squid Pirate {1}{U}{R}, 3/3
// (Alchemy: Aetherdrift, S82 GAP7 f093, #6479):
//
//	"Each creature you control with an exhaust ability has haste.
//	 Whenever you activate an exhaust ability that isn't a mana ability,
//	 copy it. You may choose new targets for the copy."
//
// The static is a layer-6 haste grant to each creature its controller
// controls whose abilities include an exhaust one. The trigger watches only
// EventActivateAbility, which a mana ability never emits (CR 605.1a), and
// copies the ability on the stack once (CR 707.10c) with the Rowan Kenrith
// emblem's copy.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1fd733a3-95bb-4b23-920e-e3f48a824fa5",
		Name:         "Sala, Deck Boss",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target != nil && source != nil && target.IsCreature() &&
				target.Controller == source.Controller && effects.OldF093HasAnExhaustAbility(target)
		}, "haste")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventActivateAbility, effects.AllOf(effects.ByYou, effects.AnExhaustAbility),
				"Sala, Deck Boss — copy that exhaust ability", effects.CopyTheTriggeringAbility),
		},
	})
}
