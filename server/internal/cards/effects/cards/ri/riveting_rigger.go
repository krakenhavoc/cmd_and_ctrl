package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riveting Rigger — Artifact Creature — Cyborg Rigger {2}{W}, 2/2 (Unstable,
// S82 GAP7 f149, #6479):
//
//	"When this creature enters, you may sacrifice another artifact. If you do,
//	 put two +1/+1 counters on this creature and it assembles a Contraption."
//
// The sacrifice is chosen as the trigger resolves (Mukotai Soulripper's
// maySacrificeOne). The counters and the assemble are "if you do", and only
// while this is still the creature that entered (CR 400.7); the creature is
// the one assembling, so as a Rigger each Steamflogger Boss you control
// doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a6d33c18-c217-4b35-b12d-0f8be1a04e9a",
		Name:         "Riveting Rigger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Riveting Rigger — you may sacrifice another artifact for two +1/+1 counters and a Contraption",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, "Riveting Rigger — sacrifice another artifact to put two +1/+1 counters on it and assemble a Contraption?",
						effects.Artifact(), true, rivetingRiggerSacrificed)
				}),
		},
	})
}

var rivetingRiggerSacrificed = effects.RegisterSacrificedOne("prompt-run/riveting-rigger-grow", func(ctx *effects.Context, _ uuid.UUID) error {
	if effects.SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	if effects.OnBattlefield(ctx.Game, ctx.Source()) {
		if err := (effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.Assemble{N: 1, ByThis: true}.Apply(ctx)
})
