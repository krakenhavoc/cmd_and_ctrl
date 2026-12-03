package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sarevok, Divine Usurper — Legendary Creature — Human Knight {3}{W}{B}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"First strike
//	 At the beginning of combat on your turn, target creature you control gains
//	 first strike and gets +X/+0 until end of turn, where X is the number of
//	 creature cards in your graveyard."
//
// A targeted beginning-of-combat trigger (SarevokPump): the target gains first
// strike and gets +X/+0, X counted as it resolves.
//
// No simplification.
func init() {
	const label = "Sarevok, Divine Usurper — target creature you control gains first strike and gets +X/+0 until end of turn (X = creature cards in your graveyard)"
	effects.Register(effects.Spec{
		OracleID:        "aeb9376f-aa8a-4ac4-ac44-3c78ba53da36",
		Name:            "Sarevok, Divine Usurper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat(label, effects.SarevokPump(label, "first strike", "creature")),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
