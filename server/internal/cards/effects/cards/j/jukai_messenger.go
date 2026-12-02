package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jukai Messenger — Creature — Human Monk {G}, 1/1 (Champions of Kamigawa,
// #5603):
//
//	"Forestwalk (This creature can't be blocked as long as defending player
//	 controls a Forest.)"
//
// A printed landwalk keyword, read through the layers at the block step
// (CR 702.14a) like Rushwood Dryad's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a8ba7a21-b2fe-42fd-87dd-6611c3105096",
		Name:            "Jukai Messenger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"forestwalk"},
	})
}
