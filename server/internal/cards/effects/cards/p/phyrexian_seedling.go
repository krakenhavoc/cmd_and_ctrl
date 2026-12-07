package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phyrexian Seedling — Creature — Phyrexian Plant {2}{G}, 0/0 (Mystery
// Booster 2 playtest, #5465):
//
//	"Phyrexian Seedling enters the battlefield with a +1/+1 counter on it.
//	 Proliferatelink (Damage dealt by this creature also causes you to
//	 proliferate that many times. You proliferate before checking for lethal
//	 damage on creatures.)"
//
// The counter is a CR 614.1c entry replacement. Proliferatelink is the
// engine's keyword (game/proliferatelink.go): each point of damage the
// Seedling deals, combat or not, is one proliferate by its controller, asked
// before the next state-based action check, so a Seedling dealt lethal
// damage in the same combat can proliferate its own +1/+1 counter and live.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c6ae196c-3700-48cd-ae40-b66d2995b8b6",
		Name:            "Phyrexian Seedling",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordProliferatelink},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters("+1/+1", 1, "Phyrexian Seedling enters the battlefield with a +1/+1 counter on it."),
		},
	})
}
