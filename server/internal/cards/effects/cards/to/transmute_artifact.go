package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Transmute Artifact — Sorcery {U}{U} (Antiquities, S82 OLD b887, #5640):
//
//	"Sacrifice an artifact. If you do, search your library for an artifact card. If that card's mana
//	 value is less than or equal to the sacrificed artifact's mana value, put it onto the battlefield.
//	 If it's greater, you may pay {X}, where X is the difference. If you do, put it onto the
//	 battlefield. If you don't, put it into its owner's graveyard. Then shuffle."
//
// The sacrifice is on resolution, not a cost, so a spell with no artifact to sacrifice does nothing
// and does not search or shuffle. The found card stays in the library until it is placed (CR 701.23),
// compared with the sacrificed artifact as it last existed (CR 608.2h); the {X} is the difference in
// mana values, and a card the player can't or won't pay for goes to the graveyard. The library is
// shuffled afterwards in every case, a failed search included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dbe792f9-22be-4972-b418-99a6190c4421",
		Name:         "Transmute Artifact",
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.OldB887TransmuteArtifact,
	})
}
