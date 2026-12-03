package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gray Merchant of Alphabet — Creature — Zombie Performer {3}{B}{B}, 2/4
// (Unfinity, S82 f159, #6479):
//
//	"When this creature enters, choose a letter. For each creature you
//	 control that has the chosen letter in its name, you gain 1 life and each
//	 opponent loses 1 life."
//
// The letter is a resolution-time choice among A to Z (an option pick), and
// the creatures are counted when the answer is given, so the Merchant itself
// counts when its name has the letter. Case does not matter. Nobody choosing
// (the controller left the game) does nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d8870f04-ada3-4688-a8c7-09a3ac0ae5e9",
		Name:         "Gray Merchant of Alphabet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Gray Merchant of Alphabet — choose a letter; for each creature you control with it in its name, you gain 1 life and each opponent loses 1 life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PickOption{
						Question: "Gray Merchant of Alphabet — choose a letter",
						Options:  effects.LetterOptions(),
						ThenKey:  grayMerchantOfAlphabetLetter,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// grayMerchantOfAlphabetLetter drains for each creature the controller has
// with the chosen letter in its name. An on-disk key: never renamed, never
// reused.
var grayMerchantOfAlphabetLetter = effects.OptionPickThen("option-pick/gray-merchant-of-alphabet-letter", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	n := 0
	for _, c := range ctx.Game.Battlefield.Cards {
		if c.Controller == ctx.Controller() && c.IsCreature() && effects.NameHasLetter(c.Effective().Name, r.Option.Label) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), n); err != nil {
		return err
	}
	for _, opp := range ctx.Opponents() {
		if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), opp, -n); err != nil {
			return err
		}
	}
	return nil
})
