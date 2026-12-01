package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spire Phantasm — Creature — Gargoyle Illusion {2}{U}{U}, 3/2 (Conspiracy:
// Take the Crown, #5540):
//
//	"Reveal this card as you draft it. The next time a player drafts a
//	 card from this booster pack, guess that card's name. Then that player
//	 reveals the drafted card.
//	 Flying
//	 When this creature enters, if you guessed correctly for a card named
//	 Spire Phantasm, draw a card."
//
// The draft-time line is C2's draft's (internal/draft/conspiracy_look.go,
// #6102, CR 905.2b): the guess is made with the pick, the next card
// drafted from the pack is revealed, and the guess is noted right or
// wrong. The enters trigger has an intervening "if" (CR 603.4), checked
// as it triggers and as it resolves. Outside a draft nothing was guessed
// and it never draws (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d5fc017a-7517-4737-ad5b-cc45f1e139ea",
		Name:            "Spire Phantasm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you guessed correctly for a card named Spire Phantasm",
				func(g *game.Game, you uuid.UUID) bool { return effects.DraftGuessedRight(g, you, "Spire Phantasm") },
				effects.On(game.EventETB, effects.Self, "Spire Phantasm — draw a card", effects.Do(effects.DrawCards{N: 1}))),
		},
	})
}
