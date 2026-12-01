package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Piledriver — Creature — Goblin Warrior {1}{R}, 1/2 (Secret Lair Drop):
//
//	"Protection from blue
//	 Whenever this creature attacks, it gets +2/+0 until end of turn for each other
//	 attacking Goblin."
//
// Protection from blue is printed. The attack trigger is Aurochs' shape with a
// different creature type and a step of +2: it counts the other attacking Goblins
// (any player's attackers, a changeling included) as it resolves, through the
// layered view, with "Goblin" read through this card's own text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4d74d12b-1ffb-482f-8bac-635a8d4d32e9",
		Name:            "Goblin Piledriver",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from blue"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked,
				"Goblin Piledriver — +2/+0 until end of turn for each other attacking Goblin",
				effects.OldC002PumpPerOtherAttacking("Goblin", 2, "Goblin Piledriver — +2/+0 for each other attacking Goblin")),
		},
	})
}
