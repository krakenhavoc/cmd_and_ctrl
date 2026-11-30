package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tetravus — Artifact Creature — Construct {6}, 1/1 (Antiquities, S82 OLD b888, #5640):
//
//	"Flying
//	 This creature enters with three +1/+1 counters on it.
//	 At the beginning of your upkeep, you may remove any number of +1/+1 counters from this creature. If
//	 you do, create that many 1/1 colorless Tetravite artifact creature tokens. They each have flying and
//	 'This token can't be enchanted.'
//	 At the beginning of your upkeep, you may exile any number of tokens created with this creature. If you
//	 do, put that many +1/+1 counters on this creature."
//
// Two upkeep triggers. The first asks how many counters to remove and makes that many Tetravite tokens, each
// linked to this object (CR 607.1d, Card.CreatedWith); the Tetravite is a catalog token with flying and
// "can't be enchanted" (#6203). The second offers the tokens linked to this object and puts one counter on
// it for each one exiled, if it is still there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "85255c26-4e74-4cf0-91a6-78ddba5abdc6",
		Name:            "Tetravus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 3, "Tetravus: enters with three +1/+1 counters on it"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Tetravus — you may remove any number of +1/+1 counters; create that many Tetravite tokens", effects.OldB888TetravusRemoveCounters),
			effects.AtYourUpkeep("Tetravus — you may exile any number of tokens created with this creature; put that many +1/+1 counters on it", effects.OldB888TetravusExileTokens),
		},
	})
}
