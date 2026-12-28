package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Intrepid Outlander — Creature — Orc Ranger {1}{G}, 2/3:
//
//	"Reach
//	 Pack tactics — Whenever this creature attacks, if you attacked with
//	 creatures with total power 6 or greater this combat, venture into
//	 the dungeon."
//
// The attackers' total power is read as the attack is declared
// (effects.S82AfrB09PackTactics).
//
// No simplification.
func init() {
	const label = "Intrepid Outlander — pack tactics: venture into the dungeon"
	effects.Register(effects.Spec{
		OracleID:        "ff8d3532-bf4f-4209-ac01-351ddc9b9423",
		Name:            "Intrepid Outlander",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.S82AfrB09PackTactics(label, effects.Do(effects.VentureIntoTheDungeon{})),
				game.Purpose{Fires: game.FiresSelfAttacks, FiresIf: game.FiresIfPackTactics, Ventures: 1}),
		},
	})
}
