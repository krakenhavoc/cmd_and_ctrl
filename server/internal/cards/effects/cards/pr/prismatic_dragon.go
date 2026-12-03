package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prismatic Dragon — Creature — Dragon {2}{W}{W}, 2/3 (Astral, digital):
//
//	"Flying
//	 During your upkeep, Prismatic Dragon becomes a random color
//	 permanently.
//	 {2}: Prismatic Dragon becomes a random color permanently."
//
// The colour is one of white, blue, black, red or green drawn from the keyed
// pick stream as the ability resolves; it replaces the Dragon's colours for
// as long as it is the same permanent (an effect with no duration, CR 611.2a),
// and the next such effect, having a later timestamp, replaces it in turn. The
// upkeep clause is a trigger at the beginning of your upkeep.
//
// No simplification.
func init() {
	const label = "Prismatic Dragon"
	effects.Register(effects.Spec{
		OracleID:        "0499a59d-5bb1-4907-874e-e89ee5e4b992",
		Name:            "Prismatic Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label+" — becomes a random color permanently", effects.OldF091ThisBecomesARandomColor(label)),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Prismatic Dragon becomes a random color permanently.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{2}"),
			Effect:  effects.OldF091ThisBecomesARandomColor(label),
		}},
	})
}
