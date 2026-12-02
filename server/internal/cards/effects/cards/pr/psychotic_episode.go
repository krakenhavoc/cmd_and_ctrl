package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychotic Episode — Sorcery {1}{B}{B} (Time Spiral, #5596):
//
//	"Target player reveals their hand and the top card of their library.
//	 You choose a card revealed this way. That player puts the chosen card
//	 on the bottom of their library.
//	 Madness {1}{B}"
//
// The hand and the top card are revealed together and the chooser picks
// among all of them (RevealHandAndTopYouChooseToBottom). Madness is the
// engine's keyword (Spec.Madness).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0ac7bacd-944d-44f4-927b-28e8c0a4371d",
		Name:         "Psychotic Episode",
		Completeness: effects.CompletenessFull,
		Madness:      "{1}{B}",
		Targets:      effects.TargetPlayer("target player"),
		OnResolve:    effects.RevealHandAndTopYouChooseToBottom("Psychotic Episode — choose a revealed card; that player puts it on the bottom of their library"),
	})
}
