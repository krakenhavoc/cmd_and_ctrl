package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swarm Saboteur — Creature — Human Ninja {1}{B}, 2/2 (Alchemy):
//
//	"Ninjutsu {B}
//	 Deathtouch
//	 Whenever this creature deals combat damage to a player, conjure a card
//	 named Virus Beetle into your hand."
//
// Ninjutsu is CR 702.49; the conjured Virus Beetle is a real card (ADR 0099
// amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4426edf7-5fbb-41a2-83b9-80bf9f04651b",
		Name:            "Swarm Saboteur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Activated:       []effects.ActivatedAbility{effects.Ninjutsu("{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Swarm Saboteur — conjure a card named Virus Beetle into your hand",
				effects.Do(effects.CheckConjure("Swarm Saboteur",
					effects.Conjure{Names: []string{"Virus Beetle"}, Zone: game.ZoneHand}))),
		},
	})
}
