package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Weaponized Scrap — Artifact Creature — Construct {4}, 6/6 (Mystery
// Booster 2 playtest, S82 GAP10 j013, seam S10-12, ADR 0235, #6479):
//
//	"Upgrade (This creature enters covering another artifact you control.
//	 If it can't, exile it. Ignore the artifact it's covering. Anywhere
//	 this card goes, cards underneath it also go. It has haste.)"
//
// effects.Upgrade: as it enters its controller names another artifact they
// control, which goes underneath it (in no zone, so every rule ignores it)
// and goes wherever it goes; with none, it is exiled instead of entering.
// It has haste.
//
// No simplification.
func init() {
	const name = "Weaponized Scrap"
	effects.Register(effects.Spec{
		OracleID:        "0f79d896-6e17-41d7-8078-0627f7e1b71b",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Replacements:    []game.ReplacementEffect{effects.Upgrade(name)},
	})
}
