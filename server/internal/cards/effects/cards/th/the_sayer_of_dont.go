package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Sayer of Don't — Legendary Creature — Human Performer {5}{Z}, 3/3
// (Unknown Event playtest, S82 gap8 g034, seam S8-19, #6479):
//
//	"({Z} is rainbow mana, one mana from any source that could add two or
//	 more colors of mana. This card is all colors.)
//	 Whenever you cast a spell, if rainbow mana was spent to cast it, put a
//	 don't counter on The Sayer of Don't.
//	 Remove two counters from The Sayer of Don't: Counter target spell."
//
// "Rainbow mana was spent to cast it" is mana from a source that could add
// two or more colours (S8-19's ManaSourceRainbow) among the mana that paid
// for the spell, read off its payment as it is cast, Smaug's shape for a
// Treasure; the payment cannot change afterwards, so the recheck as it
// resolves (CR 603.4) answers the same. The cost removes any two counters
// from it, of any kinds (Ghost-Spider's cost), not only don't counters.
//
// No simplification.
func init() {
	const name = "The Sayer of Don't"
	effects.Register(effects.Spec{
		OracleID:       "8580fa33-5bbc-4dff-9c54-226d547afd3f",
		Name:           name,
		Completeness:   effects.CompletenessFull,
		ReadsManaSpent: game.ReadsPoolManaOnly,
		WantsManaFrom:  game.ManaSourceRainbow,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Kind == game.EventCast && ev.Actor == source.Controller &&
					g.StackItemPaidForEffect(ev.CardID).Spent().From(game.ManaSourceRainbow)
			}, name+" — put a don't counter on it", func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: "don't", N: 1}.Apply(effects.NewContext(g, item))
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove two counters from The Sayer of Don't: Counter target spell.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.RemoveCountersOfAnyKindsFromThis(2),
			Targets: effects.TargetSpell("target spell"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CounterTheTargetSpell(item, effects.NewContext(g, item))
			},
		}},
	})
}
