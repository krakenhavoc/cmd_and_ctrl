package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Machinist — Creature — Goblin {4}{R}, 0/5 (Onslaught):
//
//	"{2}{R}: Reveal cards from the top of your library until you reveal a
//	 nonland card. This creature gets +X/+0 until end of turn, where X is
//	 that card's mana value. Put the revealed cards on the bottom of your
//	 library in any order."
//
// Neera's reveal-until run (RevealUntil), the mana value read off the card
// as it was revealed, and the run bottomed in the player's order. A library
// with no nonland card reveals it all and gives +0/+0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c6c4cc65-6ccb-437b-ae97-3201be95b6df",
		Name:         "Goblin Machinist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}: Reveal cards from the top of your library until you reveal a nonland card. This creature gets +X/+0 until end of turn, where X is that card's mana value. Put the revealed cards on the bottom of your library in any order.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{2}{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				run, hit := effects.RevealUntil(ctx, ctx.Controller(), func(c game.Card) bool { return !c.IsLand() },
					"Goblin Machinist — reveal cards until a nonland card")
				if len(run) == 0 {
					return nil
				}
				if hit != uuid.Nil {
					if c, ok := g.LookupCardForEffect(hit); ok {
						if err := (effects.BoostUntilEOT{Target: ctx.Source(), Power: c.ManaValue(), Label: "Goblin Machinist — +X/+0"}).Apply(ctx); err != nil {
							return err
						}
					}
				}
				return effects.TakeRestOnBottomInAnyOrder(g, effects.TakeFromLibraryResult{Player: ctx.Controller(), Source: ctx.Source(), Rest: run})
			},
		}},
	})
}
