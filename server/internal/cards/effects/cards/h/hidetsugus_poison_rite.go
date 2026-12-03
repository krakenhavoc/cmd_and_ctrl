package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hidetsugu's Poison Rite — Sorcery {3}{B} (Unknown Event, S82 gap7 batch f059,
// #6479):
//
//	"Target player with exactly seven poison counters loses the game."
//
// The target clause is a player predicate over the poison tally, judged as the
// spell is cast (CR 601.2c) and again as it resolves (CR 608.2b): a player who
// has gained or lost a poison counter since is no longer a legal target and the
// spell does nothing. Mirrodin Besieged's LoseTheGame is the effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38b832ec-bc5e-4a2d-a031-6d480dad7c43",
		Name:         "Hidetsugu's Poison Rite",
		Completeness: effects.CompletenessFull,
		Targets: effects.TargetPlayer("target player with exactly seven poison counters",
			func(_ *game.Game, _ uuid.UUID, p *game.Player) bool { return p.Poison == 7 }),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					return effects.LoseTheGame{Player: t.ID}.Apply(ctx)
				}
			}
			return nil
		},
	})
}
