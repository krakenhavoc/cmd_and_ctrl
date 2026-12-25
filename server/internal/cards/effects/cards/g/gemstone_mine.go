package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gemstone Mine — Land (EDHREC rank 3324):
//
//	"This land enters with three mining counters on it.
//	 {T}, Remove a mining counter from this land: Add one mana of any
//	 color. If there are no mining counters on this land, sacrifice
//	 it."
//
// Three untapped any-colour mana, then the land is gone. The
// counters go on through one entry replacement (b10EntersWithCounters
// — on the card before any trigger or state check sees it).
//
// The counter comes off as the cost (RemoveCounters, CR 602.5: an
// empty Mine cannot activate), and "if there are no mining counters on
// this land, sacrifice it" is the declared rider SacrificeWhenOutOf,
// read once the mana lands (CR 605.3b). Declared, the auto-tapper can
// plan the Mine, as its last resort beside a Treasure: each use is one
// of its last (#8134). Before #8134 the counter came off inside an
// opaque rider gated by a Condition (B31RemoveMiningCounterOrSacrifice,
// kept for its tail's on-disk key), which the auto-tapper never planned.
// "Any color" is the five-way pick with no identity narrowing — the card
// does not say "in your commander's color identity".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0c828f10-4775-492f-9224-1e2814ad2cad",
		Name:         "Gemstone Mine",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters("mining", 3, "Gemstone Mine: enters with three mining counters"),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				RemoveCounters: effects.RemoveCountersFromThis("mining", 1).RemoveCounters,
			},
			Produced:           "{W|U|B|R|G}",
			Label:              "{T}, Remove a mining counter: Add one mana of any color. With no mining counters left, sacrifice this land.",
			SacrificeWhenOutOf: "mining",
		}},
	})
}
