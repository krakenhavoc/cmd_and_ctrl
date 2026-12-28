package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fates' Reversal — Sorcery {1}{B}:
//
//	"Return up to one target creature card from your graveyard to your
//	 hand. Venture into the dungeon."
//
// With no target chosen the spell still resolves and ventures; with a
// target that has left the graveyard it does not resolve (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8cd88e87-6585-437a-bcad-b494fffc0544",
		Name:         "Fates' Reversal",
		Completeness: effects.CompletenessFull,
		// #8338: it ventures into the dungeon once.
		Purpose: game.Purpose{Ventures: 1},
		Targets: effects.TargetCardInGraveyard("up to one target creature card from your graveyard", effects.YouOwn(), effects.Creature()).WithCount(0, 1),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.ReturnLegalGraveyardTargetsToHand),
			effects.VentureIntoTheDungeon{},
		),
	})
}
