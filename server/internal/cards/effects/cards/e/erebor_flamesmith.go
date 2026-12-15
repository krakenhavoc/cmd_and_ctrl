package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Erebor Flamesmith — Creature — Dwarf Artificer {1}{R}, 2/1 (EDHREC
// rank 2427):
//
//	"Whenever you cast an instant or sorcery spell, this creature
//	 deals 1 damage to each opponent."
//
// The spellslinger pinger. Thousand-Year Storm's condition (the
// spell's type read off the stack, where its type line is intact)
// with Impact Tremors' payoff; the Flamesmith itself is the damage
// source, so a doubler sees it. Cast, not resolve, so a countered
// spell still pings.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6eb93545-a1a6-4447-82c5-421d8e9f023d",
		Name:         "Erebor Flamesmith",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.CastPaying(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.InstantOrSorceryCastByYou(ev, source, g)
			}, "Erebor Flamesmith — 1 damage to each opponent", effects.Do(effects.DamageEachOpponent{N: 1})),
				game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, DamageEachOpponent: 1}),
		},
	})
}
