package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Agents of HYDRA — Creature — Human Spy Villain {1}{B}, 1/1
// (Marvel Super Heroes):
//
//	"When this creature dies, create a 2/1 black Villain creature token
//	 with menace."
//
// Doomed Traveler's dies trigger; the token is the table's 2/1 black
// Villain with menace row.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "31816924-1430-4581-86e8-325e2ca16217",
		Name:         "Agents of HYDRA",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the 2/1 it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Agents of HYDRA — create a 2/1 black Villain with menace", effects.Do(effects.CreateToken{
				Template: effects.TokenCard("2/1 black Villain with menace"),
				N:        1,
			})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 1, CreatureTokenKeywords: "menace"}),
		},
	})
}
