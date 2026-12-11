package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Keeper of the Secret Lair — Legendary Creature — Merfolk Rogue {1}{U}, 2/1:
//
//	"Flash
//	 You may cast Secret Lair spells as though they had flash.
//	 Secret Lair spells you cast cost {1} less to cast."
//
// A "Secret Lair spell" is a spell whose card is a Secret Lair printing:
// the printing the deck names (ADR 0192) is from a Secret Lair product
// (S82 seam S7-10, game.Card.PrintedSecretLair). Both statics read the
// same fact: the flash grant through PermissionFilter.SecretLairOnly,
// the reduction through a cost predicate. A card with no printing (a
// token copy, a card the importer never saw) is not a Secret Lair spell.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "feae9fea-4a4b-4441-bcee-cdea20e98e1a",
		Name:            "Keeper of the Secret Lair",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		CastTimings: []game.CastTimingRule{
			effects.CastKindAsThoughFlash(game.PermissionFilter{SecretLairOnly: true},
				"You may cast Secret Lair spells as though they had flash."),
		},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Secret Lair spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SecretLairSpell()),
		},
	})
}
