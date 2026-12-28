package game

import "github.com/google/uuid"

// note_option_as_enters.go — "As this enters, choose one for each of the
// following" (CR 614.12; Catch of the Day, S82 GAP6, #5465).
//
//	"As Catch of the Day enters the battlefield, choose one for each of the
//	 following.
//	 Keyword → Vigilance; ward {3}; or islandwalk. …"
//
// choose_option.go's anchor-word choice, asked once per question. Each
// question is its own option pick, queued in printed order as the permanent
// enters, and each answer is noted for the permanent (Card.Notes, notes.go)
// rather than stored in the one Card.ChosenOption slot. The abilities
// printed after an answer carry the DesignationNoted gate, so each exists
// only while its word was chosen; before an answer, none of that question's
// abilities exist (the safe direction, as for a Siege).

// QueueNoteOptionAsEntersForEffect queues one question of a "choose one for
// each of the following" as-enters choice and returns the choice ID, or
// uuid.Nil when nothing was queued. The chosen word is noted for `source`
// (Card.Notes) and announced with EventOptionChosen, which drops the cached
// layer resolution so a gated static applies at once.
//
// Caller must hold g.mu (an AsEnters hook does).
func (g *Game) QueueNoteOptionAsEntersForEffect(chooser, source uuid.UUID, question string, options []string) uuid.UUID {
	if len(options) == 0 {
		return uuid.Nil
	}
	words := append([]string(nil), options...)
	choices := make([]ChoiceOption, len(words))
	for i, w := range words {
		choices[i] = ChoiceOption{Label: w}
	}
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Options:  choices,
		ThenKey:  noteOptionAsEntersThen,
		Carry:    []uuid.UUID{source, chooser},
		Words:    words,
	})
}

// noteOptionAsEntersThen is the answer to one question: Carry is the
// permanent and the seat asked, Words the question's words in printed order.
// A dropped prompt (NoChoiceIndex) notes nothing. An on-disk key: never
// renamed, never reused.
var noteOptionAsEntersThen OptionPickThen

func init() {
	noteOptionAsEntersThen = RegisterOptionPickThen("option-pick/note-option-as-enters", noteOptionAsEntersAnswered)
}

func noteOptionAsEntersAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) < 2 || r.Index < 0 || r.Index >= len(r.Words) {
		return nil
	}
	word := r.Words[r.Index]
	// #9427: an answer that is part of a clause that sets power and toughness
	// is written onto the copiable values (entry_form.go) and is not noted.
	if f, ok := g.entryFormChosenLocked(r.Carry[0], word); ok {
		g.BecomeEntryFormForEffect(r.Carry[0], f)
	} else {
		g.AddNoteForEffect(r.Carry[0], word)
	}
	g.EmitEvent(Event{
		Kind:   EventOptionChosen,
		Actor:  r.Carry[1],
		CardID: r.Carry[0],
		Label:  word,
	})
	return nil
}
