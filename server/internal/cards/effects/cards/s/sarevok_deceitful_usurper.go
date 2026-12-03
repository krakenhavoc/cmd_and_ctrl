package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sarevok, Deceitful Usurper — Legendary Creature — Human Knight {3}{U}{B}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"At the beginning of combat on your turn, target creature you control gets
//	 +X/+0 until end of turn, where X is the number of creature, instant, and
//	 sorcery cards in your graveyard."
//
// A targeted beginning-of-combat trigger (SarevokPump): X counts the creature,
// instant and sorcery cards in your graveyard as it resolves, each card once.
//
// No simplification.
func init() {
	const label = "Sarevok, Deceitful Usurper — target creature you control gets +X/+0 until end of turn (X = creature, instant, and sorcery cards in your graveyard)"
	effects.Register(effects.Spec{
		OracleID:     "558584a2-69eb-4cb9-b8a5-479a61214b40",
		Name:         "Sarevok, Deceitful Usurper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat(label, effects.SarevokPump(label, "", "creature", "instant", "sorcery")),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
