package effects

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f168_helpers.go — the as-enters choices and entering-creature
// readings of the Unstable Ineffable Blessings of gap7 batch f168 (S7-10,
// #6479).

// F168MaxWordsInAName is the most words any card's name has (Scryfall's
// "Our Market Research Shows That Players Like Really Long Card Names So We
// Made this Card to Have the Absolute Longest Card Name Ever Elemental" is 25),
// and so the largest number "choose a number" offers for a word count of a
// name. A name has at least one word.
const F168MaxWordsInAName = 25

// F168NumberOptions is the rows of "choose a number" over the word counts a
// name can have: "1" to F168MaxWordsInAName.
func F168NumberOptions() []string {
	out := make([]string, 0, F168MaxWordsInAName)
	for i := 1; i <= F168MaxWordsInAName; i++ {
		out = append(out, strconv.Itoa(i))
	}
	return out
}

// F168RarityOptions is the rows of "choose a rarity", Scryfall's spellings of
// the rarities a printing has with "mythic" written as the card does.
func F168RarityOptions() []string {
	return []string{"common", "uncommon", "rare", "mythic rare", "special", "bonus"}
}

// F168PrintedRarityIs reports whether c's printing has the rarity `option`
// names: Scryfall's "mythic" is the option "mythic rare".
func F168PrintedRarityIs(c game.Card, option string) bool {
	r := c.PrintedRarity()
	if r == "mythic" {
		r = "mythic rare"
	}
	return r != "" && strings.EqualFold(r, option)
}

// F168ChooseAsEnters is an as-enters option pick with the question as the card
// words it ("choose a number") rather than ChooseOptionAsEnters' "choose A or B
// or ...", which reads badly over twenty-five rows.
func F168ChooseAsEnters(question string, options []string) func(*game.Card, *Context) error {
	rows := append([]string(nil), options...)
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueChooseOptionAsEntersForEffect(card.Controller, card.InstanceID, question, rows)
		return nil
	}
}

// F168IneffableEnters is Ineffable Blessing's trigger: "whenever a creature
// you control with <the chosen thing> enters, draw a card". `matches` is given
// the option chosen as the permanent entered and the creature that entered
// (read as it is as the event is judged); nothing is chosen until the as-enters
// prompt is answered, so nothing triggers before it.
func F168IneffableEnters(label string, matches func(chosen string, c game.Card) bool) game.TriggeredAbility {
	return On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		chosen := g.ChosenOptionOf(source.InstanceID)
		if chosen == "" {
			return false
		}
		c, ok := EnteredUnderYourControl(ev, source, g, false)
		return ok && c.IsCreature() && matches(chosen, c)
	}, label, Do(DrawCards{N: 1}))
}

// F168CollectorNumberIs reports whether c's printing has a collector number
// whose number part (its leading digits, "113e" is 113) is odd (option "odd")
// or even ("even"). A printing with no collector number, or none that starts
// with a digit, is neither.
func F168CollectorNumberIs(c game.Card, option string) bool {
	n, ok := c.PrintedCollectorNumber()
	if !ok {
		return false
	}
	return (option == "odd" && n%2 == 1) || (option == "even" && n%2 == 0)
}

// F168EnteredCreatureNameWords is the words in the name of the creature as the
// layers give it, for "exactly the chosen number of words in its name".
func F168EnteredCreatureNameWords(c game.Card) int { return F157WordsInPermanentName(c) }
