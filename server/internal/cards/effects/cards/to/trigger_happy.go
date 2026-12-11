package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trigger Happy — Instant {1}{R} (Unfinity; S82 seam S10-18, owner answer
// Q27 (a), #6479):
//
//	"Choose a triggered ability of target permanent. It triggers. You
//	 control that ability."
//
// Built on the owner's adopted reading (docs/rulings/un-readings.md, Q27):
// the chosen ability goes on the stack under your control as though its
// trigger event had happened with no event objects, so words that refer to
// the event refer to nothing and count as 0, an intervening "if" is checked
// as usual, and delayed and reflexive triggers can't be chosen. The engine
// half is game.TriggerChosenAbilityForEffect (trigger_chosen_ability.go).
// The choice is made as the spell resolves, among the permanent's triggered
// abilities then; with one there is nothing to ask.
//
// The reading is the card's one caveat.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6190985c-7ec4-4313-8da5-5e46bfd7f3f7",
		Name:            "Trigger Happy",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Answers: game.AnswerValue},
		CaveatIsReading: true,
		Caveats: []string{"The chosen ability triggers as though its trigger event had happened with nothing in it: " +
			"\"that creature\", \"that player\" and \"that much\" refer to nothing and count as 0."},
		Targets: effects.TargetPermanent("target permanent"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				labels := ctx.Game.TriggeredAbilityLabelsForEffect(t.ID)
				switch len(labels) {
				case 0:
					return nil
				case 1:
					ctx.Game.TriggerChosenAbilityForEffect(t.ID, 0, item.Controller)
					return nil
				}
				options := make([]game.ChoiceOption, 0, len(labels))
				for _, l := range labels {
					options = append(options, game.ChoiceOption{Label: l})
				}
				return effects.PickOption{
					Question: "Trigger Happy — choose a triggered ability. It triggers, and you control it.",
					Options:  options,
					ThenKey:  triggerHappyChosen,
					Carry:    []uuid.UUID{t.ID},
				}.Apply(ctx)
			}
			return nil
		},
	})
}

// triggerHappyChosen makes the chosen ability trigger, keyed (#4253): the
// permanent rides the prompt as data. An on-disk key: never renamed, never
// reused.
var triggerHappyChosen = effects.OptionPickThen("option-pick/trigger-happy-ability", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || len(r.Carry) == 0 {
		return nil
	}
	ctx.Game.TriggerChosenAbilityForEffect(r.Carry[0], r.Index, ctx.Controller())
	return nil
})
