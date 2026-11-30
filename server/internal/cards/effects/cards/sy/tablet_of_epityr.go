package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tablet of Epityr — Artifact {1} (Antiquities, S82 OLD b886, #5640):
//
//	"Whenever an artifact you control is put into a graveyard from the battlefield, you may pay {1}.
//	 If you do, you gain 1 life."
//
// One trigger per artifact, the Tablet itself included. The artifact is yours as it last existed on
// the battlefield (CR 603.10a); the {1} is paid as the trigger resolves, and declining it gains
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "691896d7-9894-4845-be1d-08b053897fdb",
		Name:         "Tablet of Epityr",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB886TabletOfEpityrTrigger("Tablet of Epityr — you may pay {1}; if you do, you gain 1 life"),
		},
	})
}
