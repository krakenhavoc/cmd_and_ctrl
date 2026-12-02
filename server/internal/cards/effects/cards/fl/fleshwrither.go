package cardsfl

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fleshwrither — Creature — Horror {2}{B}{B}, 3/3 (Future Sight, S82, #5594):
//
//	"Transfigure {1}{B}{B} ({1}{B}{B}, Sacrifice this creature: Search your
//	 library for a creature card with the same mana value as this creature,
//	 put that card onto the battlefield, then shuffle. Transfigure only as a
//	 sorcery.)"
//
// Birthing Pod's search with the Fleshwrither as the sacrifice itself: the mana
// value is the one it had on the battlefield (CR 608.2h), read off the card
// that went to the graveyard. Sorcery speed (CR 602.5d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "49815e6d-b9c5-4e45-949e-34d34b3543e8",
		Name:         "Fleshwrither",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "Transfigure {1}{B}{B}",
			Purpose:      game.Purpose{Tutors: 1},
			Cost:         effects.Plus(effects.ManaCost("{1}{B}{B}"), effects.SacrificeThis()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				c, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				want := c.ManaValue()
				return effects.SearchLibrary{
					Player: item.Controller,
					Predicate: func(c game.Card) bool {
						return c.IsCreature() && c.ManaValue() == want
					},
					Dest:    game.ZoneBattlefield,
					Limit:   1,
					Shuffle: true,
					Reason:  "Transfigure — a creature card with mana value " + strconv.Itoa(want),
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
