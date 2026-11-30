package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fasting — Enchantment {W} (The Dark, S82 OLD b861, #5638):
//
//	"At the beginning of your upkeep, put a hunger counter on this enchantment.
//	 Then destroy this enchantment if it has five or more hunger counters on it.
//	 If you would begin your draw step, you may skip that step instead. If you
//	 do, you gain 2 life.
//	 When you draw a card, destroy this enchantment."
//
// Three abilities. The upkeep trigger puts the counter and then checks the
// total as it resolves (not an intervening "if"). The draw-step line is an
// Optional step-transition replacement (CR 614.10, 500.11) whose Replace
// cancels the step and gains the life (#6226, pinned by
// TestOptionalDrawStepSkipGainsLife), only for the controller's step. The
// last is a trigger on each card its controller draws.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d787c6b-ab82-42c5-b840-8f3a09af30ac",
		Name:         "Fasting",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventStepTransition},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventStepTransition || ev.StepTransitionStep != game.StepDraw || src == nil {
					return false
				}
				seat := ev.StepTransitionSeat
				return seat >= 0 && seat < len(g.Seats) && g.Seats[seat] != nil && g.Seats[seat].ID == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				ev.Cancel()
				return g.ChangePlayerLifeForEffect(src.InstanceID, src.Controller, 2)
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Optional: true,
			Label:    "Fasting — skip your draw step and gain 2 life",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Fasting — put a hunger counter on it, then destroy it if it has five or more",
				effects.Do(effects.CounterOnThis{Kind: "hunger", N: 1}, fastingDestroyAtFive{})),
			effects.WheneverYouDraw("Fasting — destroy it", effects.DestroyThisPermanent(false)),
		},
	})
}

// fastingDestroyAtFive is "Then destroy this enchantment if it has five or
// more hunger counters on it": read after the counter went on.
type fastingDestroyAtFive struct{}

func (fastingDestroyAtFive) Apply(ctx *effects.Context) error {
	if !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok || c.Counters["hunger"] < 5 {
		return nil
	}
	return effects.DestroyTarget{Target: ctx.Source()}.Apply(ctx)
}
