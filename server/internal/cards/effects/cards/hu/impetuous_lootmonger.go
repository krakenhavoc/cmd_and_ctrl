package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Impetuous Lootmonger — Creature — Human Rogue {1}{R}, 2/2 (Alchemy:
// Outlaws of Thunder Junction):
//
//	"First strike
//	 When Impetuous Lootmonger enters, discard a card, then heist target
//	 opponent's library.
//	 Whenever you cast a spell you don't own, create a tapped Treasure
//	 token."
//
// The enters trigger discards first, then heists (heist.go, S7-05). The
// cast trigger reads the spell's owner.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "84b3464c-412f-473f-b428-4a8bafd8718e",
		Name:            "Impetuous Lootmonger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Impetuous Lootmonger — discard a card, then heist target opponent's library", effects.HeistDiscardThen("Impetuous Lootmonger")),
				effects.HeistTargetOpponent(),
			),
			effects.WheneverYouCast(effects.HeistSpellYouDontOwn(), "Impetuous Lootmonger — create a tapped Treasure token",
				effects.Do(effects.CreateToken{Template: effects.TappedTreasureToken(), N: 1})),
		},
	})
}
