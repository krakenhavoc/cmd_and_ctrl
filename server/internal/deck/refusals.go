package deck

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// refusals.go words the deck check's refusals for a player: which card,
// what is wrong with it, and what to change (#9205).

// noCommanderMessage says how a pasted list names its commander.
const noCommanderMessage = `The deck has no commander: put its name on a line under "Commander:", or write *CMDR* after its row`

// cardCountMessage says how many cards to add or cut. most is 0 when the
// deck has no maximum.
func cardCountMessage(total, least, most int) string {
	need := fmt.Sprintf("needs %d", least)
	switch {
	case most == 0:
		need = fmt.Sprintf("needs at least %d", least)
	case most != least:
		need = fmt.Sprintf("needs %d to %d", least, most)
	}
	fix := fmt.Sprintf("add %d", least-total)
	if total > least {
		fix = fmt.Sprintf("cut %d", total-most)
	}
	return fmt.Sprintf("The deck has %d cards and %s, counting the commander: %s", total, need, fix)
}

// offIdentityMessage refuses a card for the colours in its identity (off)
// that leader's identity (allowed) lacks.
func offIdentityMessage(c cards.Card, off, allowed []string, leader string) string {
	theirs := "colorless"
	if len(allowed) > 0 {
		theirs = colorWords(allowed)
	}
	return fmt.Sprintf("%q has %s in its color identity, and %s is %s: take it out", c.Name, colorWords(off), leader, theirs)
}

var colorNames = map[string]string{"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green"}

// colorWords writes colour letters out: "white", "white and blue".
func colorWords(syms []string) string {
	words := make([]string, 0, len(syms))
	for _, s := range syms {
		if w := colorNames[strings.ToUpper(s)]; w != "" {
			words = append(words, w)
			continue
		}
		words = append(words, s)
	}
	switch n := len(words); n {
	case 0, 1, 2:
		return strings.Join(words, " and ")
	default:
		return strings.Join(words[:n-1], ", ") + " and " + words[n-1]
	}
}

// formatWord is a legality key as a player writes the format's name.
func formatWord(key string) string {
	if key == "" {
		return key
	}
	return strings.ToUpper(key[:1]) + key[1:]
}
