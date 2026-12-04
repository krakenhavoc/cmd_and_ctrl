package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Benalish Knight-Counselor — Creature — Human Knight {W}, 2/1 (Alchemy:
// Dominaria United, S82 GAP7 f094, #6479):
//
//	"Enlist
//	 Whenever Benalish Knight-Counselor enlists a creature, you get a
//	 one-time boon with "When you cast a creature spell, that creature
//	 enters with a +1/+1 counter on it.""
//
// Enlist is the engine's keyword (CR 702.154); the trigger watches this
// creature's own enlisting (WheneverThisEnlists) and makes one boon
// (ADR 0099 amendment 2026-11-24), whose own trigger marks the creature
// spell it watched and is gone once it has triggered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e792e7d3-43c3-4a99-be04-318af41399b0",
		Name:            "Benalish Knight-Counselor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordEnlist},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisEnlists("Benalish Knight-Counselor — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Benalish Knight-Counselor boon",
			Text:      "When you cast a creature spell, that creature enters with a +1/+1 counter on it.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.OldF093BoonCreatureEntersWithPlusOne("Benalish Knight-Counselor")},
		},
	})
}
