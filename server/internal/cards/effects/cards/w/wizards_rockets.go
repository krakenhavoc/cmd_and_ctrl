package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wizard's Rockets — Artifact {1} (The Lord of the Rings: Tales of Middle-earth, S82 OLD d129, #5472):
//
//	"This artifact enters tapped.
//	 {X}, {T}, Sacrifice this artifact: Add X mana in any combination of colors.
//	 When this artifact is put into a graveyard from the battlefield, draw a card."
//
// The second ability is a mana ability (CR 605.1a) whose cost carries the {X}
// the activator announces with it (#6125, CR 107.3a, 602.2b via 605.3a): X mana,
// each of a colour they pick. The sacrifice puts the artifact into a graveyard,
// so the draw trigger fires from it (Bitter Chill's leaves-for-the-graveyard shape).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "755153b5-81b8-4ebc-b6f8-9296654fcaa4",
		Name:         "Wizard's Rockets",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:            effects.ManaAbilityCost{Mana: "{X}", Tap: true, Sacrifice: true},
			ProducedForPaid: effects.XManaAnyCombination,
			Label:           "{X}, {T}, Sacrifice this artifact: Add X mana in any combination of colors.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Wizard's Rockets — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
