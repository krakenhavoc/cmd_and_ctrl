package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Assassin — Creature — Goblin Assassin {3}{R}{R}, 2/2 (Legions, S82 OLD
// gap batch d033, #5609):
//
//	"Whenever this creature or another Goblin enters, each player flips a coin.
//	 Each player whose coin comes up tails sacrifices a creature of their
//	 choice."
//
// One trigger per entering Goblin, any player's (Goblin is read through the
// layered view, so a changeling counts), the Assassin itself included. Each
// player flips, in APNAP order; the players who lose all sacrifice together
// afterwards, each choosing their own creature (a player with none sacrifices
// nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "faf9bb36-e537-42a8-b9ee-bf2c50b0e5bd",
		Name:         "Goblin Assassin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdict(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID == source.InstanceID {
					return true
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Goblin"))
			}, "Goblin Assassin — each player flips a coin; each player whose coin comes up tails sacrifices a creature",
				effects.OldD033EachPlayerFlips)),
		},
	})
}
