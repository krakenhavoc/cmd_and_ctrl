package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mysterious Confluence — {5} Instant (Unknown Event, GAP8 batch g010,
// #6479):
//
//	"Choose a card at random from among Righteous Confluence, Mystic
//	 Confluence, Wretched Confluence, Fiery Confluence, Verdant Confluence,
//	 Brokers Confluence, Cabaretti Confluence, Maestros Confluence, Obscura
//	 Confluence, and Riveteers Confluence. Create a copy of that card. You
//	 may cast the copy without paying its mana cost."
//
// The card is drawn from the keyed pick stream over the ten catalog entries;
// the copy is made outside the game from its catalog template (CR 707.13,
// seam S8-03) and offered for a free cast while Mysterious Confluence is
// still resolving (CR 707.12, CR 608.2g). Declining is "may"; the copy then
// ceases to exist (CR 707.10a). No simplification.
var mysteriousConfluenceCards = []string{
	"ee28937b-7ead-45ad-8448-35c51a09fb32", // Righteous Confluence
	"cd11c27b-9368-4622-bc5a-2e0b993cc42b", // Mystic Confluence
	"fb430640-81b6-4720-84d6-b8ec3af6a2c3", // Wretched Confluence
	"3c22e031-4804-4c31-bd3c-c3f29d456b34", // Fiery Confluence
	"0f786c99-d245-4b11-bcce-6e13fb1255cc", // Verdant Confluence
	"d9c6c9cc-2dbf-48ac-ad3a-c500e7074c62", // Brokers Confluence
	"99c32f20-da98-477d-9eb2-9c0b189d8d88", // Cabaretti Confluence
	"ef67a41b-a2a6-4f1b-a0d5-15560e99e387", // Maestros Confluence
	"1f2fb1dd-82e4-45fa-b2a9-7df7b8a4d533", // Obscura Confluence
	"9f0bd777-f79d-47cd-83e3-85b80d5e7942", // Riveteers Confluence
}

func init() {
	effects.Register(effects.Spec{
		OracleID:     "0f16846f-bcae-401a-a275-adb183180bdf",
		Name:         "Mysterious Confluence",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CopyRandomOneOfAndMayCastFree(ctx, mysteriousConfluenceCards)
		},
	})
}
