package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ancient Cornucopia — Artifact {2}{G} (The Big Score, #4468):
//
//	"Whenever you cast a spell that's one or more colors, you may gain 1
//	 life for each of that spell's colors. Do this only once each turn.
//	 {T}: Add one mana of any color."
//
// The number of colors is counted when the trigger is built, so a spell
// countered in response is read as it last was (CR 608.2h, per the printed
// ruling). The "may" is asked as the ability resolves (CR 603.5); a "yes"
// is what uses up the turn (B28NoteDoneThisTurn), not the cast: a "no" leaves the
// next colored spell free to trigger again, and a second trigger already on
// the stack does nothing once the life has been gained.
//
// No simplification.
func init() {
	const label = "Ancient Cornucopia — gain 1 life for each of that spell's colors"
	effects.Register(effects.Spec{
		OracleID:     "f0950c95-a297-489d-b166-74bba6af5376",
		Name:         "Ancient Cornucopia",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color.",
		}},
		Triggered: []game.TriggeredAbility{effects.Optional(game.TriggeredAbility{
			Watches: []game.EventKind{game.EventCast},
			Key:     label,
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return source != nil && ev.Actor == source.Controller &&
					effects.SpellColorCount(g, ev.CardID) > 0 &&
					!effects.B28DoneThisTurn(g, source, ancientCornucopiaDone)
			},
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Amount = effects.SpellColorCount(g, ev.CardID)
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Params.Amount <= 0 || effects.B28ItemDoneThisTurn(g, item, ancientCornucopiaDone) {
					return nil
				}
				effects.B28NoteDoneThisTurn(g, item, ancientCornucopiaDone)
				return effects.GainLife{Amount: item.Params.Amount}.Apply(effects.NewContext(g, item))
			},
		}, "Ancient Cornucopia — gain life for each of that spell's colors?")},
	})
}

// ancientCornucopiaDone is the once-each-turn record's label.
const ancientCornucopiaDone = "Ancient Cornucopia — gained life this turn"
