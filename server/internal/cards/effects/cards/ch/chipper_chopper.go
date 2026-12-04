package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chipper Chopper — Artifact Creature — Cyborg Rigger {3}{U}, 1/1 (Unstable,
// S82 GAP7 f145, #6479):
//
//	"Flying
//	 When this creature enters, you may sacrifice another artifact. If you
//	 do, put two +1/+1 counters on this creature and it assembles a
//	 Contraption."
//
// The sacrifice is asked as the trigger resolves; "if you do" runs only
// once an artifact really left. The creature is the one assembling, so as
// a Rigger each Steamflogger Boss its controller controls doubles it
// (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "71c01e90-eaf8-462e-abf9-a378dfae6a84",
		Name:            "Chipper Chopper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Chipper Chopper — may sacrifice another artifact", func(g *game.Game, item *game.StackItem) error {
				return effects.MaySacrificeOne(g, item, "Chipper Chopper — sacrifice another artifact to put two +1/+1 counters on it and assemble a Contraption?", effects.Artifact(), true, chipperChopperSacrificed)
			}),
		},
	})
}

// chipperChopperSacrificed is "if you do". An on-disk key.
var chipperChopperSacrificed = effects.RegisterSacrificedOne("prompt-run/s82-gap7-f145-chipper-chopper", func(ctx *effects.Context, _ uuid.UUID) error {
	if err := (effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
		return err
	}
	return effects.Assemble{N: 1, ByThis: true}.Apply(ctx)
})
