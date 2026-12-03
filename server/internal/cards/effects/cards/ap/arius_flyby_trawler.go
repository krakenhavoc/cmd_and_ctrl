package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arius, Flyby Trawler — Legendary Creature — Shark Pirate {U}{R}, 1/1
// (Alchemy: Aetherdrift, S82 GAP7 batch f106, #6479):
//
//	"Flying, trample
//	 Whenever Arius attacks, seek a non-Shark card. Discard that card at the
//	 beginning of the next end step.
//	 Whenever you discard one or more cards, put a +1/+1 counter on Arius."
//
// The seek (seek.go, seam S7-03) puts one non-Shark card into the hand; a
// delayed trigger discards it at the next end step if it is still in the
// hand (SeekDiscardLater). The counter trigger is one batch per discard
// (OncePerBatch): a discard of several cards at once, the end-step discard
// included, gives one counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a9efb84d-b19f-44b7-89a5-127c38b2ea6b",
		Name:            "Arius, Flyby Trawler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Arius, Flyby Trawler — seek a non-Shark card; discard that card at the beginning of the next end step",
				effects.Do(effects.SeekDiscardLater{Matches: []func(c game.Card) bool{
					func(c game.Card) bool { return !c.HasSubtypeWord("Shark") },
				}})),
			effects.OncePerBatch(effects.On(game.EventDiscardCard, effects.YouDiscardedA(func(game.Card) bool { return true }),
				"Arius, Flyby Trawler — put a +1/+1 counter on Arius",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
}
