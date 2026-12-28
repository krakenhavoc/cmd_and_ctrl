package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spoils of War — Sorcery {X}{B} (Antiquities, #5636):
//
//	"X is the number of artifact and/or creature cards in an opponent's
//	 graveyard as you cast this spell.
//	 Distribute X +1/+1 counters among any number of target creatures."
//
// X is defined by the text (CR 107.3c), from an opponent the caster
// chooses as they cast it: the opponent matters for nothing but the
// number, so the X announced must be one opponent's count, read as the
// spell is cast (#5458, S82, Spec.DefinedX), and the {X} is paid at it.
// The counters are divided among the targets as the spell is cast (CR
// 601.2d), Grove's Bounty's shape over any creatures.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3240a86-28b6-4338-9a59-1fb6f795d713",
		Name:         "Spoils of War",
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		DefinedX:     effects.XIsAnOpponentsGraveyardCount("artifact and/or creature cards", "Artifact", "Creature"),
		Targets:      effects.Beneficial(effects.TargetCreature("any number of target creatures")).WithCount(0, 0).Dividing(effects.DivideX()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PutDividedCounters(ctx, game.CounterPlusOne)
		},
	})
}
