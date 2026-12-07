package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eumidian Lifeseed — Artifact {G} (Alchemy: Edge of Eternities, Arena; S82
// gap7 batch f209, #6479):
//
//	"When this artifact enters, draft a card from Eumidian Lifeseed's
//	 spellbook.
//	 {T}: Add one mana of any color. Spend this mana only to activate abilities
//	 of land sources."
//
// The draft is the S7-18 seam (spellbooks.go). The mana is Sunken Citadel's
// spend restriction (CR 106.6): it pays only for activating an ability of a
// land source (a land's own mana ability counts, CR 605.1a), never a spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b1a28aa-cb07-4fe0-976b-c8d267c1c56d",
		Name:         "Eumidian Lifeseed",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Eumidian Lifeseed — draft a card from Eumidian Lifeseed's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Eumidian Lifeseed")})),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.OneColorOfAmount(1),
			Label:    "{T}: Add one mana of any color. Spend this mana only to activate abilities of land sources",
			Restrictions: []string{game.ManaRestrictAnyOf(
				[]string{game.ManaRestrictActivate, game.ManaRestrictType("Land")},
			)},
		}},
	})
}
