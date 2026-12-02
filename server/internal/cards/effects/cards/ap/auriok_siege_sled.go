package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Auriok Siege Sled — Artifact Creature — Juggernaut {6}, 3/5 (Darksteel, S82 OLD, #5605):
//
//	"{1}: Target artifact creature blocks this creature this turn if able.
//	 {1}: Target artifact creature can't block this creature this turn."
//
// Vortex Elemental's block requirement on the target and Kozilek's Pathfinder's
// restriction, each aimed at an artifact creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6a1a9e8a-a323-489a-b4db-b04da76662f4",
		Name:         "Auriok Siege Sled",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: Target artifact creature blocks this creature this turn if able.",
				Cost:    effects.ManaCost("{1}"),
				Targets: effects.TargetCreature("target artifact creature", effects.Artifact()),
				Effect:  auriokSiegeSledBlocksIt,
			},
			{
				Label:   "{1}: Target artifact creature can't block this creature this turn.",
				Purpose: effects.ForTargets(effects.CantBlockUntilEOT(0, 0, 0)),
				Cost:    effects.ManaCost("{1}"),
				Targets: effects.TargetCreature("target artifact creature", effects.Artifact()),
				Effect:  effects.TargetCantBlockThisCreature("Auriok Siege Sled — can't block it"),
			},
		},
	})
}

// auriokSiegeSledBlocksIt is "Target artifact creature blocks this creature this turn
// if able": a block requirement on the target toward the Sled as it is now (CR 509.1c),
// nothing if the Sled has left or come back as a new object (CR 400.7).
func auriokSiegeSledBlocksIt(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard || !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ref, ok := g.PermanentRefForEffect(ctx.Source())
	if !ok {
		return nil
	}
	return effects.BlocksAttackerUntilEOT{Blocker: t.ID, Attacker: ref, Label: "Auriok Siege Sled — blocks it this turn if able"}.Apply(ctx)
}
