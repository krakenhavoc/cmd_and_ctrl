package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skeleton Shard — Artifact {3} (Mirrodin, #5606):
//
//	"{3}, {T} or {B}, {T}: Return target artifact creature card from your
//	 graveyard to your hand."
//
// Two activated abilities, the way Granite Shard prints its pair: one for
// {3}, one for {B}, each with {T}. The target is chosen as either is
// activated and re-judged on resolution (CR 608.2b).
//
// No simplification.
func init() {
	target := func() *game.TargetSpec {
		return effects.TargetCardInGraveyard("target artifact creature card from your graveyard", effects.Artifact(), effects.Creature(), effects.YouOwn())
	}
	effects.Register(effects.Spec{
		OracleID:     "076fa82d-2a62-4590-bff7-69f0d3bee647",
		Name:         "Skeleton Shard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}, {T}: Return target artifact creature card from your graveyard to your hand.",
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Targets: target(),
				Effect:  effects.S82Mom16ReturnTargetToHand,
			},
			{
				Label:   "{B}, {T}: Return target artifact creature card from your graveyard to your hand.",
				Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost()),
				Targets: target(),
				Effect:  effects.S82Mom16ReturnTargetToHand,
			},
		},
	})
}
