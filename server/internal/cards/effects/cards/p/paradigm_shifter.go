package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paradigm Shifter — Creature — Human Wizard {1}{U}{R}, 2/2 (Alchemy: Strixhaven,
// Arena; S82 gap7 batch f212, #6479):
//
//	"When this creature enters, conjure a card of your choice from the Paradigm
//	 Spellbook into your hand.
//	 {T}: Add two mana in any combination of colors. Spend this mana only to cast
//	 instant and sorcery spells."
//
// The conjure offers the whole spellbook (S7-18, spellbooks.go). The mana is
// Resonating Lute's two mana in any combination of colors, restricted to casting
// an instant or sorcery spell (CR 106.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "21fdc935-a7e7-4f86-a530-dce41b684448",
		Name:         "Paradigm Shifter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Paradigm Shifter — conjure a card of your choice from the Paradigm Spellbook into your hand",
				effects.Do(effects.ConjureFromSpellbookOfYourChoice{Book: effects.CheckSpellbook("Paradigm Shifter"), Zone: game.ZoneHand})),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.AnyCombinationOfColors(2),
			Label:    "{T}: Add two mana in any combination of colors. Spend this mana only to cast instant and sorcery spells",
			Restrictions: []string{
				effects.ManaRestrictCast,
				effects.ManaRestrictAnyType("Instant", "Sorcery"),
			},
		}},
	})
}
