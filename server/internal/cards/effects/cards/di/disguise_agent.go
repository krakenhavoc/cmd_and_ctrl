package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Disguise Agent — {1}{U} Creature — Vedalken Detective, 1/3 (Unknown
// Event playtest, S82 GAP10 seam S10-03, #6479):
//
//	"Commanders you own have disguise. Their disguise cost is equal to
//	 their mana cost."
//
// A static granting an alternative cost (ADR 0118's granted offers, the
// one that casts face down): while the Agent is on the battlefield with
// its abilities, each commander its controller owns may be cast face down
// for {3} (CR 702.168a) from wherever it could be cast, the command zone
// with the commander tax (CR 903.8) included. The spell and the permanent
// are disguise's 2/2 with ward {2} (game.FaceDownDisguisedGranted). Its
// disguise cost is the card's mana cost: the permanent's controller may
// turn it face up for that any time they have priority (CR 702.168d), and
// CR 611.3d keeps the granted ability on the object for the rest of the
// game, so the Agent leaving does not strand it face down.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56ea497a-8b8e-49b3-af3e-ac4c99a9e7c1",
		Name:         "Disguise Agent",
		Completeness: effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{
			effects.GrantedDisguiseAtManaCostForCommandersYouOwn(),
		},
	})
}
