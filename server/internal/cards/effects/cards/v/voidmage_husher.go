package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Voidmage Husher — Creature — Human Wizard {3}{U}, 2/2 (Time Spiral, #5596):
//
//	"Flash
//	 When this creature enters, counter target activated ability. (Mana
//	 abilities can't be targeted.)
//	 Whenever you cast a spell, you may return this creature to its owner's
//	 hand."
//
// "Activated ability" is the stack item of an activated ability only (Bind's
// target clause): a triggered ability is not a legal target, and a mana
// ability never uses the stack. The return is a keyed "may" that checks the
// Husher is still the permanent that triggered (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "cdb1f944-a5ac-4683-a4eb-eebb82feea8d",
		Name:            "Voidmage Husher",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Voidmage Husher — counter target activated ability", effects.CounterTheChosenSpell),
				effects.AbilityOnStack("target activated ability", effects.S82OldD101ActivatedAbilityOnly())),
			effects.WheneverYouCast(nil, "Voidmage Husher — you may return this creature to its owner's hand", func(g *game.Game, item *game.StackItem) error {
				return effects.MayChoice{
					Question: "Voidmage Husher — return it to its owner's hand?",
					YesLabel: "Return it",
					NoLabel:  "Keep it",
					Then:     voidmageHusherReturn,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// voidmageHusherReturn is the "yes": return the Husher to its owner's hand if
// it is still the permanent that triggered. Keyed.
var voidmageHusherReturn = effects.MayYes("confirm/voidmage-husher-return", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	if effects.SourceIsNewObject(ctx.Game, ctx.Item) || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	return effects.BounceToHand{Target: ctx.Source()}.Apply(ctx)
})
