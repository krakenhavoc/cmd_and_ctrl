package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fugitive Wizard — Creature — Human Wizard {U}, 1/1 (Duel Decks: Ajani vs.
// Nicol Bolas, S82 gap batch c014, #5555):
//
//	"(no rules text)"
//
// A vanilla body, registered so the catalog knows it (see Ancient Carp). The
// cost, types and body ride game.Card from Scryfall, so the Spec is the key
// and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "381fa2a9-69fc-4558-a0ac-fb99c6f8d77f",
		Name:         "Fugitive Wizard",
		Completeness: effects.CompletenessFull,
	})
}
