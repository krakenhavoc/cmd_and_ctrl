package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chatterstorm and Awaken the Woods — Sorcery {1}{G} (Unknown Event, S82
// gap7 f054, #6479):
//
//	"Create a 1/1 green Forest Dryad Squirrel land creature token. (It's
//	 affected by summoning sickness.)
//	 Storm (When you cast this spell, copy it for each spell cast before it
//	 this turn.)"
//
// Storm is the keyword (Mind's Desire's shape); every copy makes its own
// token. The token is a Land Creature with the Forest subtype, so it taps
// for {G} by the basic land type's own rule (CR 305.6), and it is summoning
// sick as any creature that came under its controller's control this turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fba0feaa-a43d-44f3-a317-b25ba7b3dabe",
		Name:         "Chatterstorm and Awaken the Woods",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.TokenCard("1/1 green Forest Dryad Squirrel"), N: 1}.Apply(ctx)
		},
	})
}
