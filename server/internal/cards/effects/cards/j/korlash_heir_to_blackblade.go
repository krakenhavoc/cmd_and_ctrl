package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Korlash, Heir to Blackblade — Legendary Creature — Zombie Warrior {2}{B}{B},
// */* (Future Sight, S82, #5594):
//
//	"Korlash's power and toughness are each equal to the number of Swamps you
//	 control.
//	 {1}{B}: Regenerate Korlash.
//	 Grandeur — Discard another card named Korlash, Heir to Blackblade: Search
//	 your library for up to two Swamp cards, put them onto the battlefield
//	 tapped, then shuffle."
//
// A characteristic-defining ability counting the Swamps (read through the
// source's text) its controller has, the shared regeneration row, and a
// grandeur row (Oriss's cost shape) whose search takes up to two cards with the
// Swamp subtype, tapped.
//
// No simplification.
func init() {
	const name = "Korlash, Heir to Blackblade"
	regenerate := effects.RegenerateThisRow("{1}{B}")
	regenerate.Label = "{1}{B}: Regenerate Korlash."
	effects.Register(effects.Spec{
		OracleID:     "09f99b5a-66cf-4178-ae64-29f2004fe899",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			Label:     "Korlash's power and toughness are each equal to the number of Swamps you control.",
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				swamp := source.TextSubtype("Swamp")
				n := 0
				for _, o := range g.Battlefield.Cards {
					if o.Controller == source.Controller && o.HasSubtype(swamp) {
						n++
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
		Activated: []effects.ActivatedAbility{
			regenerate,
			{
				Label:   "Grandeur — Discard another card named Korlash, Heir to Blackblade: Search your library for up to two Swamp cards, put them onto the battlefield tapped, then shuffle.",
				Purpose: game.Purpose{Lands: 2, Answers: game.AnswerValue},
				Cost:    effects.DiscardCardsMatching(1, "another card named "+name, func(c game.Card) bool { return c.Name == name }),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					swamp := ctx.TextSubtype("Swamp")
					return effects.SearchLibrary{
						Player:        ctx.Controller(),
						Predicate:     func(c game.Card) bool { return c.HasSubtype(swamp) },
						Dest:          game.ZoneBattlefield,
						Limit:         2,
						UpTo:          true,
						Shuffle:       true,
						TappedOnEntry: true,
						Reason:        "Korlash — up to two Swamp cards",
					}.Apply(ctx)
				},
			},
		},
	})
}
