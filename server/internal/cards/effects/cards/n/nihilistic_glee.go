package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nihilistic Glee — Enchantment {2}{B}{B} (Dissension, S82 OLD gap d072, #5598):
//
//	"{2}{B}, Discard a card: Target opponent loses 1 life and you gain 1 life.
//	 Hellbent — {1}, Pay 2 life: Draw a card. Activate only if you have no cards
//	 in hand."
//
// The first row's discard is a cost (the controller's choice, CR 118.8) and its
// effect is Vengeful Bloodwitch's TargetPlayerLosesYouGain{N: 1}. The hellbent row is
// Sea Gate Wreckage's NoCardsInHand activation condition (checked as it is
// activated; with no cards in hand there is nothing to discard for the first
// row, so the two never combine), paying {1} and 2 life; a player may pay life
// only with that much life to give (CR 119.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7243fd7-e30f-4b7a-a1e8-ca16366b6c49",
		Name:         "Nihilistic Glee",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}{B}, Discard a card: Target opponent loses 1 life and you gain 1 life.",
				Cost:    effects.Plus(effects.ManaCost("{2}{B}"), effects.DiscardN(1, "a card")),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect:  effects.Do(effects.TargetPlayerLosesYouGain{N: 1}),
			},
			{
				Label:     "Hellbent — {1}, Pay 2 life: Draw a card. Activate only if you have no cards in hand.",
				Purpose:   game.Purpose{Answers: game.AnswerValue, Draws: 1},
				Cost:      effects.Plus(effects.ManaCost("{1}"), effects.PayLife(2)),
				Condition: effects.NoCardsInHand(),
				Effect:    effects.B36DrawOne,
			},
		},
	})
}
