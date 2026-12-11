package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Renet, Temporal Apprentice — Legendary Creature — Human Wizard
// {3}{U}{U}, 4/3 (Teenage Mutant Ninja Turtles, #4457):
//
//	"Flash
//	 When Renet enters, return each other nonland permanent that entered
//	 this turn to its owner's hand."
//
// The enters trigger is a mass bounce (BounceAllMatching, one
// simultaneous event) over the per-turn entry tally, read as the trigger
// resolves: every nonland permanent other than this Renet that entered
// the battlefield this turn, whoever controls it. "Other" is this
// object (CR 109.1), so a second Renet that entered this turn goes back.
// A permanent that has been on the battlefield since an earlier turn
// stays, and so does a land.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6c754808-86a6-43d3-8aeb-96ec19f7396c",
		Name:            "Renet, Temporal Apprentice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		// A bounce sweep of nonland permanents that spares those already
		// on the battlefield before this turn (ADR 0126 owner decision 2).
		Purpose: effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepBounce, Partial: true}}, game.AnswerRemove|game.AnswerMakesBlocker),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Renet, Temporal Apprentice — return each other nonland permanent that entered this turn to its owner's hand",
				func(g *game.Game, item *game.StackItem) error {
					self := item.SourceCardID
					return effects.BounceAllMatching{
						Match: func(g *game.Game, _ uuid.UUID, c game.Card) bool {
							return c.InstanceID != self && !c.IsLand() && g.EnteredThisTurn(c.InstanceID)
						},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
