package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fear of Sleep Paralysis — Enchantment Creature — Nightmare {5}{U}, 6/6:
//
//	"Flying
//	 Eerie — Whenever this creature or another enchantment you control
//	 enters and whenever you fully unlock a Room, tap up to one target
//	 creature and put a stun counter on it.
//	 Stun counters can't be removed from permanents your opponents control."
//
// The eerie half is the shared Eerie trigger (a creature that is an
// enchantment is "an enchantment you control", itself included). The
// lock is Spec.CounterRemovalLocks (#1824, ADR 0058's 2026-10-08
// amendment): a prohibition read at the one counter-removal choke
// point, so an opponent's stunned permanent keeps its counter through
// every untap step, and a removal effect or a counter-removal cost
// can't take it either. Your own permanents' stun counters come off
// as usual. The lock lifts the moment this leaves the battlefield.
//
// The tap and the stun counter are declared steps (#9892), so the
// trigger-order check reads them: two of these triggers, or one beside a
// draw, go on the stack without asking.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a3a1f149-febe-4ff6-9e34-8b82ef21c2ee",
		Name:            "Fear of Sleep Paralysis",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Eerie("Fear of Sleep Paralysis — tap and stun up to one target creature (eerie)",
				effects.Do(effects.TapChosenTarget{}, effects.CounterOnChosenTarget{Kind: game.CounterStun, N: 1})), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
		},
		CounterRemovalLocks: []game.CounterRemovalLock{{
			Counter: game.CounterStun,
			Locks: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return g.IsOpponent(source.Controller, target.Controller)
			},
			Label: "Stun counters can't be removed from permanents your opponents control.",
		}},
	})
}
