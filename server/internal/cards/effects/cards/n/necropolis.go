package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Necropolis — Artifact Creature — Wall {5}, 0/1 (The Dark, S82 OLD b861,
// #5638):
//
//	"Defender
//	 Exile a creature card from your graveyard: Put X +0/+1 counters on this
//	 creature, where X is the exiled card's mana value."
//
// Balduvian Dead's exile-a-creature-card cost, with the card read back
// through ctx.Exiled() as the ability resolves: it is in exile under the same
// instance ID, so its mana value is its printed one. The counters go on this
// object only while it is still the creature the ability came from (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c84adca4-19dd-432d-a363-e98d3b699af8",
		Name:            "Necropolis",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Exile a creature card from your graveyard: Put X +0/+1 counters on this creature, where X is the exiled card's mana value.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ExileFromGraveyard(1, "a creature card", effects.IsCreatureCard),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				exiled := ctx.Exiled()
				if len(exiled) == 0 {
					return nil
				}
				c, ok := g.LookupCardForEffect(exiled[0])
				if !ok {
					return nil
				}
				mv, ok := g.ManaValueForEffect(c)
				if !ok || mv <= 0 {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: "+0/+1", N: mv}.Apply(ctx)
			},
		}},
	})
}
