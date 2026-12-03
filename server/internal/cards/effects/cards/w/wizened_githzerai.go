package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wizened Githzerai — Creature — Gith Monk {1}{U}, 2/1 (Alchemy: Baldur's
// Gate, S82 GAP7 f115, #6479):
//
//	"Psionic Adept — Whenever Wizened Githzerai becomes blocked by a
//	 creature, that creature perpetually gets -2/-0."
//
// One trigger for each creature that blocks it (CR 509.1 and 603.2): the
// blocking creature's card perpetually gets -2/-0 (S7-04), so it stays
// weakened in every zone.
//
// No simplification.
func init() {
	const label = "Psionic Adept — that creature perpetually gets -2/-0"
	effects.Register(effects.Spec{
		OracleID:     "6175428d-2f4a-4538-a571-decffa36843e",
		Name:         "Wizened Githzerai",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, effects.BecameBlockedByACreature, label, effects.Gap7F115BlockerPerpetuallyShrinks),
		},
	})
}
