package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragonweave Tapestry — Artifact {4} (Alchemy: Tarkir: Dragonstorm, Arena; S82
// gap7 batch f212, #6479):
//
//	"When this artifact enters, conjure Dragonweave Tapestry's spellbook into
//	 your library twice, then shuffle.
//	 Whenever you cast a Dragon or Omen spell, draw a card.
//	 {T}: Add one mana of any color."
//
// Conjuring a spellbook conjures every card of the checked-in list (S7-18,
// spellbooks.go), so twice is the whole list two times over, each card a new
// object, into the library, and then the library is shuffled. A Dragon spell has
// the Dragon creature type and an Omen spell the Omen subtype, read through the
// layered view.
//
// No simplification.
func init() {
	book := effects.Spellbook(effects.CheckSpellbook("Dragonweave Tapestry"))
	twice := append(append([]string(nil), book...), book...)
	effects.Register(effects.Spec{
		OracleID:     "471d5eea-5c20-4d7e-92b3-7c6fde69fa69",
		Name:         "Dragonweave Tapestry",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Dragonweave Tapestry — conjure Dragonweave Tapestry's spellbook into your library twice, then shuffle",
				effects.Do(effects.CheckConjure("Dragonweave Tapestry", effects.Conjure{Names: twice, Zone: game.ZoneLibrary, Shuffle: true}))),
			effects.WheneverYouCast(effects.Or(effects.HasSubtype("Dragon"), effects.HasSubtype("Omen")),
				"Dragonweave Tapestry — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.OneColorOfAmount(1),
			Label:    "{T}: Add one mana of any color",
		}},
	})
}
