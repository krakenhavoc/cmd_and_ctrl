package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Su-Chi — Artifact Creature — Construct {4}, 4/4 (Antiquities, S82 OLD b888, #5640):
//
//	"When this creature dies, add {C}{C}{C}{C}."
//
// Cathodion's trigger with one more mana. It is an ordinary triggered ability, not a mana ability (CR 605.1b), so
// the mana comes as the trigger resolves and empties at the end of that step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a28d53e-c789-47de-8f3e-a251843ac596",
		Name:         "Su-Chi",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Su-Chi — add {C}{C}{C}{C}", effects.Do(effects.AddMana{Produced: "{C}{C}{C}{C}"})),
		},
	})
}
