package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stinging Scorpion — Host Creature — Scorpion {4}{B}, 3/2 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, target creature an opponent controls gets
//	 -1/-1 until end of turn."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The target is chosen as the trigger goes on the stack and re-checked as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "90d936b9-6da8-4c99-9133-f7b27839ee24",
		Name:         "Stinging Scorpion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Stinging Scorpion — target creature an opponent controls gets -1/-1 until end of turn", stingingScorpionResolve),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))),
		},
	})
}

func stingingScorpionResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.UntilEndOfTurn(ctx, t.ID, nil, "Stinging Scorpion — -1/-1", game.ModifyPTMod(-1, -1))
}
