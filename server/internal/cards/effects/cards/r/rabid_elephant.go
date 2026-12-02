package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rabid Elephant — Creature — Elephant {4}{G}, 3/4 (Odyssey, S82 gap batch d019,
// #5613):
//
//	"Whenever this creature becomes blocked, it gets +2/+2 until end of turn for
//	 each creature blocking it."
//
// One trigger per attacker however many creatures block it (CR 509.1h); the
// blockers are counted as it resolves (ThisGetsForEachBlocker), Gang of Elk's
// clause.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9daed342-e773-43ec-a8e2-98126b505e8a",
		Name:         "Rabid Elephant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, effects.ThisBecomesBlocked,
				"Rabid Elephant — it gets +2/+2 until end of turn for each creature blocking it",
				effects.ThisGetsForEachBlocker(2, 2, "Rabid Elephant — +2/+2 for each creature blocking it")),
		},
	})
}
