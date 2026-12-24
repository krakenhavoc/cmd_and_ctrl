package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vivify — Instant {2}{G} (Odyssey, #5613):
//
//	"Target land becomes a 3/3 creature until end of turn. It's still a land.
//	 Draw a card."
//
// Mishra's Groundbreaker's animation, with a stated duration: the creature type
// added (layer 4) and a base 3/3 set (layer 7b) on the object as targeted
// (CR 611.2a, 400.7), until end of turn. Then the controller draws. With an
// illegal target the whole spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b58e277-a969-4c7f-8143-ee4f6bd1e3ed",
		Name:         "Vivify",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target land", effects.Land()),
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerAnimate},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.BecomeCreatureUntilEOT{
				Target: id, Types: []string{"Creature"}, SetPower: 3, SetToughness: 3,
				Label: "Vivify — a 3/3 creature until end of turn",
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
		},
	})
}
