package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ureni's Counsel — Sorcery {6}{U} (Alchemy: Tarkir: Dragonstorm, S82 GAP7
// batch f112, #6479):
//
//	"This spell costs {1} less to cast for each Dragon card in your
//	 library.
//	 Seek a Dragon card.
//	 Harmonize {8}{R}{R}"
//
// The reduction is counted from the caster's library as the cost is worked
// out (CR 601.2f). Harmonize is a graveyard cast whose cost a tapped creature
// can reduce (CR 702.180a). The seek (seek.go, seam S7-03) takes one Dragon
// card at random into the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "91617de2-4aab-4efc-94a1-053dfaac3ae5",
		Name:             "Ureni's Counsel",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Tutors: 1},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Harmonize("{8}{R}{R}")},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				if q.Game == nil {
					return 0
				}
				p := q.Game.PlayerByIDForEffect(q.Controller)
				if p == nil || p.Library == nil {
					return 0
				}
				n := 0
				for _, c := range p.Library.Cards {
					if c.HasSubtypeWord("Dragon") {
						n++
					}
				}
				return n
			}, "This spell costs {1} less to cast for each Dragon card in your library."),
		},
		OnResolve: effects.ResolveSteps(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Dragon") }}),
	})
}
