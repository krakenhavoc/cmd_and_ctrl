package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Abyssal Lotus — Artifact {0} (NAU, S82 gap batch e002, #6479):
//
//	"This artifact enters tapped.
//	 Descend 8 — {T}, Exile this artifact: Add three mana of any one color.
//	 Activate only if there are eight or more permanent cards in your
//	 graveyard."
//
// Black Lotus's mana ability with the exile-self cost in place of the
// sacrifice, gated on the descend count (CR 110.4, read at activation) and
// the self enters-tapped replacement.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b",
		Name:         "Abyssal Lotus",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Zones:    []game.ZoneKind{game.ZoneBattlefield},
			Cost:     effects.ManaAbilityCost{Tap: true, ExileSelf: true},
			Produced: effects.OneColorOfAmount(3),
			Label:    "Descend 8 — {T}, Exile this artifact: Add three mana of any one color. Activate only if there are eight or more permanent cards in your graveyard.",
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return effects.PermanentCardsInGraveyard(g, controller) >= 8
			},
		}},
	})
}
