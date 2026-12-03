package effects

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f157_helpers.go — printed-card facts and name words that the
// Unstable and Unsanctioned cards of gap7 batch f157 read (S7-10, #6479).

// F157WordsInName is the number of words in a card's name: runs of
// characters between spaces. Unstable's rulings count a hyphenated word as
// one word ("Hyphenated words are one word"), and a comma stays with the word
// before it ("Phoebe, Head of S.N.E.A.K." is four words).
func F157WordsInName(name string) int {
	return len(strings.Fields(name))
}

// F157WordsInPermanentName is the words in the name of a permanent as the
// layers see it (a copy effect, a name sticker, a combined creature).
func F157WordsInPermanentName(c game.Card) int {
	return F157WordsInName(c.Effective().Name)
}

// F157EnteredWithBorder is "whenever a creature you control with the chosen
// border enters": a creature that entered under your control whose printing's
// border is `border` ("white" or "silver", Scryfall's spelling). A creature
// with no printing (a token) has no border to match.
func F157EnteredWithBorder(border string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := EnteredUnderYourControl(ev, source, g, false)
		if !ok || !c.IsCreature() {
			return false
		}
		p := c.Facts()
		return p != nil && strings.EqualFold(p.BorderColor, border)
	}
}

// F157EnteredWithFlavorText is "whenever a creature you control with flavor
// text enters" (withFlavor) or "without flavor text" (!withFlavor). A card
// with no printing, as a token or a copy is, has no flavor text.
func F157EnteredWithFlavorText(withFlavor bool) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := EnteredUnderYourControl(ev, source, g, false)
		if !ok || !c.IsCreature() {
			return false
		}
		return c.PrintedHasFlavorText() == withFlavor
	}
}

// F157IneffableBorder is Ineffable Blessing's border trigger: the chosen
// border read off the source as the event is judged.
func F157IneffableBorder(label string, effect Effect) game.TriggeredAbility {
	white, silver := F157EnteredWithBorder("white"), F157EnteredWithBorder("silver")
	return On(game.EventETB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		switch g.ChosenOptionOf(source.InstanceID) {
		case "white-bordered":
			return white(ev, source, ch, g)
		case "silver-bordered":
			return silver(ev, source, ch, g)
		}
		return false
	}, label, effect)
}

// F157FirstLetterOfArtist is the upper-cased first letter of the artist's name
// on a card's printing, and false for a card with no artist (no printing) or
// one whose name does not start with a letter.
func F157FirstLetterOfArtist(c game.Card) (string, bool) {
	name := strings.TrimSpace(c.PrintedArtist())
	if name == "" {
		return "", false
	}
	r, _ := utf8.DecodeRuneInString(name)
	if !unicode.IsLetter(r) {
		return "", false
	}
	return strings.ToUpper(string(r)), true
}

// F157NoteArtistLetterOfSpell is Abstract Iguanart's trigger body: note the
// first letter of the cast spell's artist's name; if that letter was not
// already noted, put a +1/+1 counter on this creature.
func F157NoteArtistLetterOfSpell(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	letter, ok := F157FirstLetterOfArtist(spell)
	if !ok {
		return nil
	}
	if !g.AddNoteForEffect(item.SourceCardID, letter) {
		return nil
	}
	return AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(NewContext(g, item))
}
