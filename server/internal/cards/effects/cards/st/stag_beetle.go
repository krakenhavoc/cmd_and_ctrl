package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stag Beetle — Creature — Insect {3}{G}{G}, 0/0 (Onslaught, S82, #5610):
//
//	"This creature enters with X +1/+1 counters on it, where X is the number
//	 of other creatures on the battlefield."
//
// Cindering Cutthroat's counted entry replacement (CR 614.1c): X is read as it
// enters, over every other creature on the battlefield whoever controls it, so
// it never sits at 0/0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "75b2da25-e551-4add-a252-6d4789366b5f",
		Name:         "Stag Beetle",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterPlusOne, func(g *game.Game, src *game.Card) int {
				n := 0
				for _, c := range g.BattlefieldCardsForEffect() {
					if !g.SeesForEffect(src.Controller, &c) {
						continue
					}
					if c.IsCreature() && c.InstanceID != src.InstanceID {
						n++
					}
				}
				return n
			}, "Stag Beetle: enters with a +1/+1 counter for each other creature on the battlefield"),
		},
	})
}
