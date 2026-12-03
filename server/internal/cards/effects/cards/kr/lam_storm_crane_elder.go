package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lam, Storm Crane Elder — Legendary Creature — Human Monk {2}{W}{W}, 3/3
// (Alchemy):
//
//	"Prowess
//	 Whenever you cast a noncreature spell, conjure a card named Monastery
//	 Mentor onto the battlefield."
//
// Prowess is printed; the trigger is an ordinary cast trigger, and Monastery
// Mentor is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "82772f84-95f3-4084-abb8-935242d42a95",
		Name:            "Lam, Storm Crane Elder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Noncreature(), "Lam, Storm Crane Elder — conjure a card named Monastery Mentor onto the battlefield",
				effects.Do(effects.CheckConjure("Lam, Storm Crane Elder",
					effects.Conjure{Names: []string{"Monastery Mentor"}, Zone: game.ZoneBattlefield}))),
		},
	})
}
