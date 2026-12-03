package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Curve Keeper — Legendary Creature — Human Soldier {4}{W}{W}, 3/3
// (Unknown Event, S82 gap7 batch f073, #6479):
//
//	"Creatures you control get +X/+0, where X is the greatest number of
//	 consecutive nonland, nontoken permanents in a mana curve you control.
//	 (For example, if you have permanents with mana value 3, 4, and 5,
//	 creatures you control get +3/+0. If you're missing 4, they only get
//	 +1/+0.)"
//
// X is the longest run of consecutive mana values among the nonland,
// nontoken permanents its controller has (zero counts as a value, and two
// permanents with the same value make one step). It is read through the
// layer-7 static each time the layers are computed, so it moves as
// permanents enter and leave.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ca5b1e3-4fb3-4438-839b-e1b680aee108",
		Name:         "The Curve Keeper",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			Label:    "Creatures you control get +X/+0, where X is the greatest number of consecutive nonland, nontoken permanents in a mana curve you control.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Power += curveKeeperLongestCurve(g, source.Controller)
			},
		}},
	})
}

// curveKeeperLongestCurve is the greatest number of consecutive mana values
// among player's nonland, nontoken permanents.
func curveKeeperLongestCurve(g *game.Game, player uuid.UUID) int {
	seen := map[int]bool{}
	for i := range g.Battlefield.Cards {
		p := &g.Battlefield.Cards[i]
		if p.Controller != player || p.IsLand() || p.IsToken() {
			continue
		}
		seen[p.ManaValue()] = true
	}
	best := 0
	for mv := range seen {
		if seen[mv-1] {
			continue // not the start of a run
		}
		n := 0
		for seen[mv+n] {
			n++
		}
		if n > best {
			best = n
		}
	}
	return best
}
