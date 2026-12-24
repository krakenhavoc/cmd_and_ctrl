package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jodah's Avenger — Creature — Shapeshifter {5}{U}, 4/4 (Time Spiral, #5595,
// S82 gap batch d083):
//
//	"{0}: Until end of turn, this creature gets -1/-1 and gains your choice of
//	 double strike, protection from red, vigilance, or shadow."
//
// Multiform Wonder's shape: the shrink lands at once and the choice is a prompt
// as the ability resolves, one option per keyword in the printed order. Each
// activation is its own, so it may be done again and again until the creature
// dies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1b4a6cf-ac9c-410f-9982-31e371d49aed",
		Name:         "Jodah's Avenger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{0}: Until end of turn, this creature gets -1/-1 and gains your choice of double strike, protection from red, vigilance, or shadow.",
			Purpose: effects.GrantsOneOf(game.Purpose{Answers: game.AnswerCombatGrant}, -1, -1, "double strike", "vigilance", "shadow"),
			Cost:    effects.ManaCost("{0}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if err := effects.ThisGetsUntilEndOfTurn(-1, -1, "Jodah's Avenger — -1/-1 until end of turn")(g, item); err != nil {
					return err
				}
				return effects.PickOption{
					Question: "Jodah's Avenger gains which until end of turn?",
					Options: []game.ChoiceOption{
						{Label: "Double strike"}, {Label: "Protection from red"}, {Label: "Vigilance"}, {Label: "Shadow"},
					},
					Grants:  jodahsAvengerKeywords,
					ThenKey: jodahsAvengerKeyword,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// jodahsAvengerKeywords are the four choices, in the order the question lists
// them.
var jodahsAvengerKeywords = []string{"double strike", game.ProtectionFromColor("R"), "vigilance", "shadow"}

var jodahsAvengerKeyword = effects.OptionPickThen("option-pick/jodahs-avenger-keyword", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(jodahsAvengerKeywords) {
		return nil
	}
	return effects.ThisGainsKeywordUntilEndOfTurn(jodahsAvengerKeywords[r.Index], "Jodah's Avenger — "+jodahsAvengerKeywords[r.Index]+" until end of turn")(ctx.Game, ctx.Item)
})
