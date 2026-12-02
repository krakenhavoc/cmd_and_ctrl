package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Death's-Head Buzzard — Creature — Bird {1}{B}{B}, 2/1 (Scourge, S82 older-set
// gap d026, #5608):
//
//	"Flying
//	 When this creature dies, all creatures get -1/-1 until end of turn."
//
// Havoc Demon's death trigger with a smaller shrink: a layer 7c -1/-1 on every
// creature on the battlefield as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0dd73855-6a7a-4eb4-80e0-1509f9397e5a",
		Name:            "Death's-Head Buzzard",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.WhenThisDies("Death's-Head Buzzard — all creatures get -1/-1 until end of turn",
					effects.Do(effects.BoostUntilEOT{Match: effects.Creature(), Power: -1, Toughness: -1, Label: "Death's-Head Buzzard — -1/-1"})),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1}}),
		},
	})
}
