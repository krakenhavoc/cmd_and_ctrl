package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// choose_option_question.go — an as-enters option pick whose prompt reads as
// the card words it (S82 gap7 f168 and f169, #6479).

// ChooseOptionAsEntersAsking is "As this permanent enters, choose a number /
// a rarity / a consonant / a watermark": an option pick over `options` whose
// prompt header is `question` as the card words it, where ChooseOptionAsEnters
// would write "choose A or B or ..." and read badly over seventeen or sixty
// rows. The answer is stored as the permanent's chosen option, read with
// game.Game.ChosenOptionOf or Card.ChosenOption.
func ChooseOptionAsEntersAsking(question string, options []string) func(*game.Card, *Context) error {
	rows := append([]string(nil), options...)
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueChooseOptionAsEntersForEffect(card.Controller, card.InstanceID, question, rows)
		return nil
	}
}
