package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Harrowing Swarm — Sorcery {1}{G} (Alchemy: Duskmourn, S82 GAP7 f094,
// #6479):
//
//	"Manifest dread. Then each face-down creature you control gains "This
//	 permanent costs {2} less to turn face up" and "When this permanent is
//	 turned face up, if it's a creature, put a +1/+1 counter on it.""
//
// The grant is the keyed tail of the manifest dread, so it runs once the
// manifested card has landed and counts it (CR 701.62); the set of face-down
// creatures is locked as it runs (CR 611.2c) and the abilities last with no
// stated duration (CR 611.2a). The discount is a special-action cost
// modifier carried by the recipient (turning a face-down permanent up is
// CR 116.2b), the counter a granted turned-face-up trigger checking the
// type as it resolves, so a manifested noncreature card that was turned up
// gets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "068e44dc-578b-4d58-b354-4077bd222e1c",
		Name:         "Harrowing Swarm",
		Completeness: effects.CompletenessFull,
		Grants:       []effects.AbilityGrant{effects.OldF094HarrowingSwarmBundle()},
		OnResolve:    effects.OldF094HarrowingSwarmResolve,
	})
}
