package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Syr Konrad's Squire — Creature — Human Knight {1}{B}, 2/2 (Unknown Event):
//
//	"Whenever Syr Konrad's Squire dies, or is put into a graveyard from
//	 anywhere other than the battlefield, or leaves your graveyard, or is
//	 put into exile, or is put into your library, or is returned to your
//	 hand from the battlefield or graveyard, or is phased out, it deals 1
//	 damage to each opponent."
//
// One printed trigger over seven clauses of its own moves, so one row
// (WhenThisMoves, S9-14): each move is one event and triggers once, even
// when it matches two clauses (exiled from your graveyard). "It" is the card
// wherever it now is, the source of the damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "700ebb6e-3b8e-458d-9051-636c4cf651dc",
		Name:         "Syr Konrad's Squire",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisMoves("Syr Konrad's Squire — 1 damage to each opponent",
				effects.Do(effects.DamageEachOpponent{N: 1}),
				effects.SelfMoveIntoGraveyard, effects.SelfMoveLeavesGraveyard, effects.SelfMoveIntoExile, effects.SelfMoveIntoLibrary,
				effects.SelfMoveToHandFromBattlefieldOrGraveyard, effects.SelfMovePhasedOut),
		},
	})
}
