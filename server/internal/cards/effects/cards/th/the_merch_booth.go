package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Merch Booth — Plane — MagicCon (Unknown Event playtest; S82 GAP9
// h013, seam S9-06, #6479):
//
//	"When you planeswalk here, at the beginning of your upkeep, and whenever
//	 you roll the planar die, you get ❖. Spend ❖ only during your turn.
//	 ❖ — Create a Food token.
//	 ❖ ❖ — Create a 1/1 colorless Toy artifact creature token named Fblthp.
//	 ❖ ❖ ❖ ❖ — Draw two cards."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller, normally the
// active player (CR 901.6). ❖ is a counter on the player (CounterMerch), a
// resource with no rule but this card's. The first ability is one trigger
// with three conditions: planeswalking here (the starting plane does not
// trigger it, CR 901.5), the planar controller's upkeep, and any roll of
// the planar die by the planar controller (CR 901.9). The three "❖ —"
// abilities are the plane's activated abilities, each spending that many ❖
// as its cost (SpendPlayerCounters); they function from the command zone
// (CR 311.4, seam S9-02), only the planar controller may activate them
// (CR 901.6), and "Spend ❖ only during your turn" is their condition. ❖
// you keep after planeswalking away has nothing to spend it on. The Fblthp
// token is defined by this text (SelfDefinedTokens).
//
// No simplification.
func init() {
	const (
		name   = "The Merch Booth"
		oracle = "d5ffad08-6601-4186-8b4f-2c22860f1b4d"
	)
	fblthp := effects.SelfDefinedTokenRow("1/1 colorless Toy artifact creature named Fblthp", oracle)
	command := []game.ZoneKind{game.ZoneCommand}
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverYouRollThePlanarDie(name+" — you get ❖",
				effects.Do(effects.GetPlayerCounters{Kind: effects.CounterMerch, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:     "❖ — Create a Food token.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Zones:     command,
			Cost:      effects.SpendPlayerCounters(effects.CounterMerch, 1),
			Condition: effects.DuringYourTurn(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Template: effects.FoodToken(), N: 1}.Apply(effects.NewContext(g, item))
			},
		}, {
			Label:     "❖ ❖ — Create a 1/1 colorless Toy artifact creature token named Fblthp.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Zones:     command,
			Cost:      effects.SpendPlayerCounters(effects.CounterMerch, 2),
			Condition: effects.DuringYourTurn(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Template: fblthp, N: 1}.Apply(effects.NewContext(g, item))
			},
		}, {
			Label:     "❖ ❖ ❖ ❖ — Draw two cards.",
			Purpose:   game.Purpose{Draws: 2, Answers: game.AnswerValue},
			Zones:     command,
			Cost:      effects.SpendPlayerCounters(effects.CounterMerch, 4),
			Condition: effects.DuringYourTurn(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DrawCards{N: 2}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
