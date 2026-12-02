package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Threaten — Sorcery {2}{R} (Onslaught, #5610):
//
//	"Untap target creature and gain control of it until end of turn. That
//	 creature gains haste until end of turn. (It can attack and {T} this
//	 turn.)"
//
// Word of Seizing's body (untap, take until end of turn, haste, in printed
// order) on a creature-only target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3dc8d15a-3ca7-4d1f-a819-c1b7f947a59e",
		Name:         "Threaten",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.TspB1UntapGainControlAndHaste("Threaten"),
	})
}
