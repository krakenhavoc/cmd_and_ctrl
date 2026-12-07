package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// note_option.go — "As this enters, choose one for each of the following"
// (CR 614.12; Catch of the Day, S82 GAP6). choose_option.go's anchor-word
// choice with several questions: each question is its own prompt, asked in
// printed order, and each answer is noted for the permanent (Card.Notes).
// An ability printed after an answer carries the NotedIs gate, so it exists
// only while that answer was chosen:
//
//	AsEnters: NoteOptionsAsEnters("Catch of the Day",
//	    []string{"Vigilance", "Ward {3}", "Islandwalk"}, …),
//	Static:   []game.StaticAbility{StaticWhenNoted("Vigilance", …)},

// NoteOptionsAsEnters builds the Spec.AsEnters that asks each question
// (a list of the card's own words) of the entering permanent's controller.
func NoteOptionsAsEnters(label string, questions ...[]string) func(*game.Card, *Context) error {
	qs := make([][]string, len(questions))
	for i, q := range questions {
		qs[i] = append([]string(nil), q...)
	}
	return func(card *game.Card, ctx *Context) error {
		for _, q := range qs {
			ctx.Game.QueueNoteOptionAsEntersForEffect(card.Controller, card.InstanceID, label+" — choose "+joinOr(q), q)
		}
		return nil
	}
}

// WhenNoted stamps the NotedIs gate onto a triggered ability.
func WhenNoted(option string, t game.TriggeredAbility) game.TriggeredAbility {
	t.ActiveWhen = game.NotedIs(option)
	return t
}

// StaticWhenNoted stamps the NotedIs gate onto a static ability.
func StaticWhenNoted(option string, s game.StaticAbility) game.StaticAbility {
	s.ActiveWhen = game.NotedIs(option)
	return s
}
