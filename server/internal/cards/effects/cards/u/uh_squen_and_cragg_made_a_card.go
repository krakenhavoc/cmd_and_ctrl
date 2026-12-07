package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uh, Squen & Cragg Made a Card — Enchantment {1}{B/G} (Unknown Event
// playtest, S82 GAP8 g047, S8-29, #6479):
//
//	"+1/+1 counters give −1/−1 and −1/−1 counters give +1/+1. (They're
//	 still +1/+1 and −1/−1 counters. The effects are just backwards.)"
//
// The counters stay what they are (CR 122.1a: their kind, the CR 704.5q
// cancel, every "+1/+1 counter" reader), and only what they do to power
// and toughness is reversed. The engine adds a permanent's P/T counters
// after the layer pass (ptWithCounters), so the reversal is a layer-7c
// static that subtracts twice what the two kinds add, read from the
// permanent's counters as the pass runs: the sum is the counters'
// effect backwards, and a P/T switch in 7d crosses both halves alike.
//
// Two of these say the same thing, not twice the thing: the reversal is
// not cumulative. Only one instance applies, the one with the lowest
// instance ID among those on the battlefield, so a second copy changes
// nothing and the reversal ends only when the last one leaves.
//
// No simplification.
func init() {
	const oracle = "2fa6a0b2-de61-4eba-9ace-01b6ea2de802"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Uh, Squen & Cragg Made a Card",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "+1/+1 counters give −1/−1 and −1/−1 counters give +1/+1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				if !target.IsCreature() || target.Counters[game.CounterPlusOne] == target.Counters[game.CounterMinusOne] {
					return false
				}
				for _, c := range g.Battlefield.Cards {
					if c.OracleID == oracle && c.InstanceID.String() < source.InstanceID.String() {
						return false
					}
				}
				return true
			},
			Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
				d := target.Counters[game.CounterPlusOne] - target.Counters[game.CounterMinusOne]
				c.Power -= 2 * d
				c.Toughness -= 2 * d
			},
		}},
	})
}
