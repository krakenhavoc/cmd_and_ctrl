package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aretopolis — Plane — Kephalai (Planechase Anthology, S82 gap7, #6479):
//
//	"When you planeswalk to Aretopolis and at the beginning of your upkeep,
//	 put a scroll counter on Aretopolis, then you gain life equal to the number
//	 of scroll counters on it.
//	 When Aretopolis has ten or more scroll counters on it, planeswalk.
//	 Whenever chaos ensues, put a scroll counter on Aretopolis, then draw cards
//	 equal to the number of scroll counters on it."
//
// A plane (ADR 0216 §6). The counters sit on the face-up planar card itself
// (PutCountersOnFaceUpPlanarCardForEffect, as Pompeii's), and both counts are
// read right after the counter lands. "When Aretopolis has ten or more scroll
// counters on it" is a CR 603.8 state trigger asked of the face-up plane like a
// permanent's: it goes on the stack as soon as the tenth counter is there, even
// mid-resolution of the counter's own ability, and its planeswalk is the
// planar controller's (CR 901.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6ab4159-e04e-4991-8a9b-9da302c98e9d",
		Name:         "Aretopolis",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Aretopolis — put a scroll counter on it, then gain life equal to its scroll counters",
				func(g *game.Game, item *game.StackItem) error {
					n, ok := g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, aretopolisScroll, 1)
					if !ok {
						return nil
					}
					return effects.GainLife{Player: item.Controller, Amount: n}.Apply(effects.NewContext(g, item))
				}),
			effects.WhenThisHasAtLeast(aretopolisScroll, 10, "Aretopolis — it has ten or more scroll counters on it: planeswalk",
				func(g *game.Game, item *game.StackItem) error {
					return g.PlaneswalkForEffect(item.Controller)
				}),
			effects.WheneverChaosEnsues("Aretopolis — put a scroll counter on it, then draw cards equal to its scroll counters",
				func(g *game.Game, item *game.StackItem) error {
					n, ok := g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, aretopolisScroll, 1)
					if !ok {
						return nil
					}
					return effects.DrawCards{Player: item.Controller, N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

const aretopolisScroll = "scroll"
