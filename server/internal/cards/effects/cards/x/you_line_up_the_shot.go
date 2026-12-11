package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Line Up the Shot — Instant {G} (Baldur's Gate, Arena Alchemy; #6479):
//
//	"Choose one —
//	 • Aim for the Wyvern — Conjure a card named Plummet into your hand.
//	 • Aim for the Cursed Amulet — Conjure a card named Naturalize into your
//	   hand.
//	 • Fire a Warning Shot — Draw a card."
//
// A choose-one modal spell with no targets; each mode is its own step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb892a6b-4c5d-49bc-95f9-8c36f7e344fe",
		Name:         "You Line Up the Shot",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Modes: effects.ChooseOne(
			effects.Mode("Aim for the Wyvern — Conjure a card named Plummet into your hand."),
			effects.Mode("Aim for the Cursed Amulet — Conjure a card named Naturalize into your hand."),
			effects.Mode("Fire a Warning Shot — Draw a card."),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			switch {
			case ctx.HasMode(0):
				return effects.CheckConjure("You Line Up the Shot", effects.Conjure{Names: []string{"Plummet"}, Zone: game.ZoneHand}).Apply(ctx)
			case ctx.HasMode(1):
				return effects.CheckConjure("You Line Up the Shot", effects.Conjure{Names: []string{"Naturalize"}, Zone: game.ZoneHand}).Apply(ctx)
			case ctx.HasMode(2):
				return effects.DrawCards{N: 1}.Apply(ctx)
			}
			return nil
		},
	})
}
