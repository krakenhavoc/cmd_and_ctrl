package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Draining Whelk — Creature — Illusion {4}{U}{U}, 1/1 (Time Spiral, S82 OLD gap
// batch d094, #5596):
//
//	"Flash
//	 Flying
//	 When this creature enters, counter target spell. Put X +1/+1 counters on
//	 this creature, where X is that spell's mana value."
//
// Mystic Snake's enters trigger with Access Denied's read: the spell's mana
// value is taken before the counter removes it from the stack (CR 608.2h), {X}
// counted as chosen (CR 202.3e), and the counters go on only while the Whelk is
// still the object that triggered (CR 400.7). A spell that can't be countered
// still gives its mana value. A target gone by resolution makes the whole
// ability do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8ce7f05c-6352-49e8-95b3-8ab87106b75e",
		Name:            "Draining Whelk",
		Purpose:         game.Purpose{Answers: game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Draining Whelk — counter target spell, then put X +1/+1 counters on it", effects.OldD094CounterSpellThenCounters),
				effects.TargetSpell("target spell")),
		},
	})
}
