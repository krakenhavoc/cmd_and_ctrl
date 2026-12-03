package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Menagerie Curator — Creature — Human Citizen {1}{G}, 1/3 (Alchemy: New
// Capenna, S82 GAP7 f099, #6479):
//
//	"{T}: Add one mana of any one color. Spend this mana only to cast a
//	 creature spell.
//	 Whenever you cast a creature spell that doesn't share a creature type
//	 with a creature card in your library, draw a card."
//
// The mana is the shared restricted any-color tap ability. The trigger reads
// the spell on the stack and every creature card in the caster's library as it
// triggers: it draws unless some library creature card shares a creature type
// with the spell (game.SharesCreatureType: a changeling shares with every
// creature that has any type, a creature printed with no type shares with none).
// The library is not searched, revealed or shuffled; an empty one shares nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74791c9c-1232-490a-b62a-3e6071ff206c",
		Name:         "Menagerie Curator",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{W|U|B|R|G}",
			Restrictions: []string{effects.ManaRestrictCast, effects.ManaRestrictType("Creature")},
			Label:        "Add one mana of any one color. Spend this mana only to cast a creature spell",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventCast || ev.Actor != source.Controller {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !spell.IsCreature() {
					return false
				}
				p := g.PlayerByIDForEffect(source.Controller)
				if p == nil {
					return false
				}
				for i := range p.Library.Cards {
					if p.Library.Cards[i].IsCreature() && game.SharesCreatureType(&spell, &p.Library.Cards[i]) {
						return false
					}
				}
				return true
			}, "Menagerie Curator — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
