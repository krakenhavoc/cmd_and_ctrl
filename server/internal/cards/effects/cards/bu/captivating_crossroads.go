package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Captivating Crossroads — Land (Alchemy: Wilds of Eldraine, S82 GAP7 f101,
// #6479):
//
//	"During your first three turns of the game, Captivating Crossroads
//	 enters tapped if you were the starting player.
//	 As Captivating Crossroads enters, choose a color.
//	 {T}: Add one mana of the chosen color."
//
// The tapped entry is a replacement read as the land enters (CR 614.12): it
// is tapped only when the entering player was the starting player (the seat
// that took the game's first turn) and it is one of that player's own first
// three turns (TurnsBegunFor counts an extra turn). The colour choice and
// the chosen-colour mana are Forsaken Crossroads'.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95ce4b73-4b5a-49bd-992e-66f6489dba78",
		Name:         "Captivating Crossroads",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersTappedUnless(func(g *game.Game, controller uuid.UUID) bool {
				return !effects.Gap7F101StartingPlayerFirstThreeTurns(g, controller)
			}),
		},
		AsEnters: effects.ChooseColorAsEnters(game.ColorForMana, "Captivating Crossroads"),
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			ProducedFunc: effects.ProducedChosenColor(),
			Label:        "Add one mana of the chosen color",
		}},
	})
}
