package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ignite Memories — Sorcery {4}{R} (Time Spiral, S82 OLD gap batch d096,
// #5596):
//
//	"Target player reveals a card at random from their hand. Ignite Memories
//	 deals damage to that player equal to that card's mana value.
//	 Storm (When you cast this spell, copy it for each spell cast before it this
//	 turn. You may choose new targets for the copies.)"
//
// Grapeshot's storm trigger (CR 702.40) with Cursed Scroll's random reveal from
// the target's hand (the game's keyed random stream, announced to the table).
// The mana value is read as the card is revealed, {X} counting as 0 in a hand
// (CR 202.3e), and an empty hand reveals nothing and deals no damage. Each copy
// picks its own target and its own card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5f186092-0f87-4a0f-ac45-fff5359c93ae",
		Name:         "Ignite Memories",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		OnResolve:    effects.OldD096RevealRandomThenDamage,
	})
}
