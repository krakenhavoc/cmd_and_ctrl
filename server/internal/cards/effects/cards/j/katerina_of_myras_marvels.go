package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Katerina of Myra's Marvels — Legendary Creature — Human Performer
// {2}{W}{W}, 3/3 (Unfinity, S82 f159, #6479):
//
//	"As Katerina of Myra's Marvels enters, choose a letter.
//	 Whenever you cast a spell whose name begins with the chosen letter,
//	 create a white 2/2 Cat creature token with flying.
//	 Partner (You can have two commanders if they both have partner.)"
//
// The letter is a CR 614.12 as-enters choice among A to Z, kept on the
// permanent (Card.ChosenOption); until it is answered nothing is chosen and
// nothing triggers. "Begins with" is CR 123.6d's reading (case ignored, a
// leading character that is not a letter skipped), judged on the name the
// spell was cast under.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b5c46daa-a2cf-453d-b47c-94e86ac58780",
		Name:            "Katerina of Myra's Marvels",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		AsEnters:        effects.ChooseOptionAsEnters("Katerina of Myra's Marvels", alphabetWords()...),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller || source.ChosenOption == "" {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.NameBeginsWithLetter(c.Effective().Name, source.ChosenOption)
			}, "Katerina of Myra's Marvels — create a white 2/2 Cat creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white Cat with flying"), N: 1})),
		},
	})
}

// alphabetWords is the letters as the words a ChooseOptionAsEnters offers.
func alphabetWords() []string {
	opts := effects.LetterOptions()
	out := make([]string, len(opts))
	for i, o := range opts {
		out[i] = o.Label
	}
	return out
}
