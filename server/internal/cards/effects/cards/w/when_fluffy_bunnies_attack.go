package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// When Fluffy Bunnies Attack — Instant {3}{B} (Unhinged, #6479 f163):
//
//	"Target creature gets -X/-X until end of turn, where X is the number of
//	 times the letter of your choice appears in that creature's name."
//
// "The letter of your choice" is a keyed option pick of the 26 letters made
// as the spell resolves (a table waiting on it is a restore point), and the
// target rides the prompt as its carry. A letter and its capital are the same
// letter (CR 123.6d); punctuation and spaces are not letters. The name is
// read when the letter is chosen, from the creature as it stands (CR 201.2).
// If the target has become illegal the spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aa1a8ce6-3668-4d58-a791-1c9aa82d7a6d",
		Name:         "When Fluffy Bunnies Attack",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			options := make([]game.ChoiceOption, 0, 26)
			for r := 'A'; r <= 'Z'; r++ {
				options = append(options, game.ChoiceOption{Label: string(r)})
			}
			return effects.PickOption{
				Question: "When Fluffy Bunnies Attack — choose a letter",
				Options:  options,
				ThenKey:  fluffyBunniesLetterThen,
				Carry:    []uuid.UUID{item.Targets[0].ID},
			}.Apply(ctx)
		},
	})
}

var fluffyBunniesLetterThen = effects.OptionPickThen("option-pick/when-fluffy-bunnies-attack-letter", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 || r.Option.Label == "" {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(r.Carry[0])
	if !ok || !effects.OnBattlefield(ctx.Game, r.Carry[0]) {
		return nil
	}
	x := effects.LettersInName(c.Effective().Name, []rune(r.Option.Label)[0])
	return effects.BoostUntilEOT{Target: r.Carry[0], Power: -x, Toughness: -x, Label: "When Fluffy Bunnies Attack"}.Apply(ctx)
})
