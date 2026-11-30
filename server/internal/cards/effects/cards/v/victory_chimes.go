package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Victory Chimes — Artifact {3} (Commander 2021, #5504):
//
//	"Untap this artifact during each other player's untap step.
//	 {T}: A player of your choice adds {C}."
//
// Bender's Waterskin's untap clause, and a mana ability whose mana goes
// to the player the activator names (#5458, S82: a printed output with
// nothing to pick, game.ManaAbilityShape.ChosenPlayerAdds). Choosing a
// player is not targeting, so it stays a mana ability (CR 605.1a) and
// resolves as it is activated (CR 605.3b). The auto-tapper never plans
// it; choosing yourself is an ordinary "{T}: Add {C}".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be8b36ce-52c1-4ca0-9141-4c9a80dca3ea",
		Name:         "Victory Chimes",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:             effects.ManaAbilityCost{Tap: true},
			Produced:         "{C}",
			Label:            "A player of your choice adds {C}",
			ChosenPlayerAdds: true,
		}},
		UntapStep: []game.UntapStepPermission{
			effects.UntapSelfDuringEachOtherPlayersUntapStep(
				"Victory Chimes — untap this artifact"),
		},
	})
}
