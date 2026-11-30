package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Miter — Artifact {3} (Antiquities, S82 OLD b887, #5640):
//
//	"Whenever an artifact you control is put into a graveyard from the battlefield, if it wasn't
//	 sacrificed, you may pay {3}. If you do, draw a card."
//
// One trigger per artifact, the Miter itself included. The artifact is yours as it last existed
// (CR 603.10a) and a sacrifice (Event.LeaveCause) does not count; a destroyed, state-based or
// otherwise binned artifact does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57f0c89c-79ad-4786-9497-c7e668620fc0",
		Name:         "Urza's Miter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB887UrzasMiterTrigger("Urza's Miter — you may pay {3}; if you do, draw a card"),
		},
	})
}
