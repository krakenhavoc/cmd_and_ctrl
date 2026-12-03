package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sarevok, Ferocious Usurper — Legendary Creature — Human Knight {3}{B}{R}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"Menace
//	 At the beginning of combat on your turn, target creature you control gains
//	 menace and gets +X/+0 until end of turn, where X is the number of creature
//	 cards in your graveyard."
//
// A targeted beginning-of-combat trigger (SarevokPump): the target gains menace
// and gets +X/+0, X counted as it resolves.
//
// No simplification.
func init() {
	const label = "Sarevok, Ferocious Usurper — target creature you control gains menace and gets +X/+0 until end of turn (X = creature cards in your graveyard)"
	effects.Register(effects.Spec{
		OracleID:        "62aedf66-1fac-450c-a05e-01015543458e",
		Name:            "Sarevok, Ferocious Usurper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat(label, effects.SarevokPump(label, "menace", "creature")),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
