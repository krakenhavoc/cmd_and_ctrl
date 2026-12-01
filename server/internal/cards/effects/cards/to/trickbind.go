package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Trickbind — Instant {1}{U} (Secret Lair Drop):
//
//	"Split second (As long as this spell is on the stack, players can't cast spells or
//	 activate abilities that aren't mana abilities.)
//	 Counter target activated or triggered ability. If a permanent's ability is countered
//	 this way, activated abilities of that permanent can't be activated this turn. (Mana
//	 abilities can't be targeted.)"
//
// Split second is the engine's keyword (CR 702.61), so the targeted ability can't be
// responded to. The counter is Defabricate's Stifle (a stack item of either kind), then
// Interdict's lock: the permanent the ability came from, read before it was countered,
// has every one of its activated abilities, mana abilities included (CR 605.1a), refused
// until end of turn, pinned to the object it was (CR 400.7). An ability whose source is not
// a permanent (a spell's or a card's in another zone) locks nothing. If the ability is
// gone as Trickbind resolves, its target is illegal and nothing happens (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0c2abd2a-ca98-45d2-8dd1-984d2c0c266a",
		Name:            "Trickbind",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordSplitSecond},
		Purpose:         game.Purpose{Answers: game.AnswerRemove},
		Targets:         effects.AbilityOnStack("target activated or triggered ability"),
		OnResolve:       effects.OldC004TrickbindResolves,
	})
}
