package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rin and Seri, Inseparabler — Legendary Creature — Dog Cat Scientist
// {R/G}{G/W}, 3/2 (Mystery Booster 2 playtest, #5465):
//
//	"All Cats you control are Dogs in addition to their other types.
//	 All Dogs you control are Cats in addition to their other types.
//	 Cats and Dogs you control have haste."
//
// Two layer-4 statics over the creatures you control (this one included),
// each appending a type and keeping the rest, and a layer-6 haste grant
// that reads the types after layer 4: every Cat or Dog you control is both.
//
// Every creature type is read through this card's text (CR 612.2).
//
// No simplification.
func init() {
	adds := func(have, add string) game.StaticAbility {
		return game.StaticAbility{
			Label: "All " + have + "s you control are " + add + "s in addition to their other types.",
			Layer: game.Layer4Type,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller && target.IsCreature() && target.HasSubtype(source.TextSubtype(have))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if t := source.TextSubtype(add); !effects.HasFold(c.Subtypes, t) {
					c.Subtypes = append(c.Subtypes, t)
				}
			},
		}
	}
	haste := effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsCreature() &&
			(target.HasSubtype(source.TextSubtype("Cat")) || target.HasSubtype(source.TextSubtype("Dog")))
	}, "haste")
	haste.Label = "Cats and Dogs you control have haste."
	effects.Register(effects.Spec{
		OracleID:     "db906e6b-b006-4035-b799-721d5921cfee",
		Name:         "Rin and Seri, Inseparabler",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{adds("Cat", "Dog"), adds("Dog", "Cat"), haste},
	})
}
