package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thelon of Havenwood — Legendary Creature — Elf Druid {G}{G}, 2/2 (Time
// Spiral, #5596):
//
//	"Each Fungus creature gets +1/+1 for each spore counter on it.
//	 {B}{G}, Exile a Fungus card from a graveyard: Put a spore counter on
//	 each Fungus on the battlefield."
//
// The static reads each Fungus's OWN spore counters (the target's, not the
// source's), Thelon's own side included, in layer 7c. The cost is one card
// from a single graveyard (any player's), as Night Soil's is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c673b7b0-c1e7-4bcd-8fe0-66d83f22ecb9",
		Name:         "Thelon of Havenwood",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Each Fungus creature gets +1/+1 for each spore counter on it.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.HasSubtype(source.TextSubtype("Fungus"))
			},
			Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
				n := target.Counters[effects.S82OldB853SporeCounter]
				c.Power += n
				c.Toughness += n
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label: "{B}{G}, Exile a Fungus card from a graveyard: Put a spore counter on each Fungus on the battlefield.",
			Cost: effects.Plus(effects.ManaCost("{B}{G}"),
				effects.ExileFromASingleGraveyard(1, "a Fungus card from a graveyard", func(c game.Card) bool { return c.HasSubtypeWord("Fungus") })),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.S82OldD101SporeOnEachFungus,
		}},
	})
}
