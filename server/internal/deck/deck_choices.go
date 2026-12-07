package deck

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// deck_choices.go — S82 seam S9-07 (#6479, owner answer Q7 (a)): the
// choices a card asks its owner to make while building the deck, stored on
// the card's row of the deck list.
//
// A few playtest and Un cards ask for a choice "as you create your deck"
// (Cryptic Spires circles two colours, Unknown Event Shores one), "before the
// game begins" (The Strixhaven-Lorwyn Rover's college and Lorwyn creature
// type, The Generational Historian's year). The choice is part of the deck:
// the deck checker reads it (the Rover's colour identity, the Historian's
// year) and the card reads it in every zone (game.Card.DeckChoices).
//
// No deck site exports such a choice, so it is written in C2's deck text,
// after the card's name and printing:
//
//	1 Cryptic Spires (PLST) ELD-264 {choice: W, U}
//	1 The Strixhaven-Lorwyn Rover {choice: Lorehold, Kithkin}
//	1 The Generational Historian {choice: 1997}
//
// ParseText reads the marker into Entry.Choices, Resolve normalises it per
// card (a colour becomes its WUBRG letter), List.Text writes it back, and
// ToGameCards stamps it on every copy. A choice is deck data, like the
// printing a row names: it says nothing about the person (ADR 0149).
//
// Which choice a card asks for is read off its printed text, as the partner
// and Rulebreaker clauses are, so the table below names phrases, not cards.
// A card the table does not know asks for nothing; a choice written on such
// a card, a missing choice and a malformed one are all refused (CodeDeckChoice),
// since the server never chooses for the player.

// CodeDeckChoice flags a card whose deck-building choice is missing,
// malformed or written on a card that asks for none. Fatal.
const CodeDeckChoice = "deck_choice"

// deckChoiceMarker is the text dialect's "{choice: a, b}" suffix.
var deckChoiceMarker = regexp.MustCompile(`(?i)\s*\{\s*choice\s*:\s*([^}]*)\}`)

// cutDeckChoice removes a "{choice: ...}" marker from a deck-text row and
// returns the marker's text. ok is false when the row has no marker.
func cutDeckChoice(line string) (rest, choice string, ok bool) {
	m := deckChoiceMarker.FindStringSubmatchIndex(line)
	if m == nil {
		return line, "", false
	}
	return strings.TrimSpace(line[:m[0]] + line[m[1]:]), strings.TrimSpace(line[m[2]:m[3]]), true
}

// splitDeckChoice is a marker's comma-separated values, trimmed.
func splitDeckChoice(raw string) []string {
	var out []string
	for _, v := range strings.Split(raw, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// formatDeckChoice is the marker List.Text writes after a row.
func formatDeckChoice(choices []string) string {
	if len(choices) == 0 {
		return ""
	}
	return " {choice: " + strings.Join(choices, ", ") + "}"
}

// deckChoiceRule is one printed phrase that asks for a deck-building choice.
type deckChoiceRule struct {
	// phrase is matched case-insensitively against the card's oracle text.
	phrase string
	// want says what to write, for the violation message.
	want string
	// normalize checks and normalises the written values.
	normalize func(vals []string) ([]string, bool)
	// commanderOnly is "if <this card> is your commander, choose ...": a
	// copy in the command zone asks for the choice, and a copy anywhere
	// else may not make one.
	commanderOnly bool
	// collegeIdentity is the Rover's "This card has the color identity
	// of the college chosen this way": the first value is a college.
	collegeIdentity bool
}

// StrixhavenColleges are the five Strixhaven colleges and their colours,
// in WUBRG order (Strixhaven: School of Mages).
var StrixhavenColleges = map[string][]string{
	"Lorehold":    {"W", "R"},
	"Prismari":    {"U", "R"},
	"Quandrix":    {"U", "G"},
	"Silverquill": {"W", "B"},
	"Witherbloom": {"B", "G"},
}

// LorwynCreatureTypes are the Rover's eight printed Lorwyn creature types.
var LorwynCreatureTypes = []string{"Elemental", "Elf", "Faerie", "Giant", "Goblin", "Kithkin", "Merfolk", "Treefolk"}

var deckChoiceRules = []deckChoiceRule{
	{
		// Cryptic Spires.
		phrase:    "As you create your deck, circle two of the colors below",
		want:      "two different colours, e.g. {choice: W, U}",
		normalize: func(v []string) ([]string, bool) { return choiceColors(v, 2) },
	},
	{
		// Unknown Event Shores.
		phrase:    "When building your deck, choose white, blue, black, red, or green",
		want:      "one colour, e.g. {choice: G}",
		normalize: func(v []string) ([]string, bool) { return choiceColors(v, 1) },
	},
	{
		// The Generational Historian.
		phrase:        historianPhrase,
		want:          "a year, e.g. {choice: 1997}",
		normalize:     choiceYear,
		commanderOnly: true,
	},
	{
		// The Strixhaven-Lorwyn Rover.
		phrase:          "choose a Strixhaven college and a Lorwyn creature type",
		want:            "a Strixhaven college and a Lorwyn creature type, e.g. {choice: Lorehold, Kithkin}",
		normalize:       choiceCollegeAndType,
		collegeIdentity: true,
	},
}

// deckChoiceRuleOf is the choice c's printed text asks for, or nil.
func deckChoiceRuleOf(c cards.Card) *deckChoiceRule {
	for i := range deckChoiceRules {
		r := &deckChoiceRules[i]
		for _, t := range oracleTexts(c) {
			if strings.Contains(strings.ToLower(t), strings.ToLower(r.phrase)) {
				return r
			}
		}
	}
	return nil
}

// AsksDeckChoice reports whether c's printed text asks for a deck-building
// choice this file knows.
func AsksDeckChoice(c cards.Card) bool { return deckChoiceRuleOf(c) != nil }

// choiceColorNames maps a written colour to its WUBRG letter.
var choiceColorNames = map[string]string{
	"w": "W", "white": "W",
	"u": "U", "blue": "U",
	"b": "B", "black": "B",
	"r": "R", "red": "R",
	"g": "G", "green": "G",
}

// choiceColors reads exactly n different colours, returned in WUBRG order.
func choiceColors(vals []string, n int) ([]string, bool) {
	if len(vals) != n {
		return nil, false
	}
	seen := map[string]bool{}
	for _, v := range vals {
		l, ok := choiceColorNames[strings.ToLower(v)]
		if !ok || seen[l] {
			return nil, false
		}
		seen[l] = true
	}
	var out []string
	for _, l := range []string{"W", "U", "B", "R", "G"} {
		if seen[l] {
			out = append(out, l)
		}
	}
	return out, true
}

// firstYear is the year Magic was first released; no card was released
// before it.
const firstYear = 1993

// choiceYear reads one four-digit year, 1993 or later.
func choiceYear(vals []string) ([]string, bool) {
	if len(vals) != 1 {
		return nil, false
	}
	y, err := strconv.Atoi(vals[0])
	if err != nil || y < firstYear || y > 9999 {
		return nil, false
	}
	return []string{strconv.Itoa(y)}, true
}

// choiceCollegeAndType reads a college and a Lorwyn creature type, in
// either order, returned college first.
func choiceCollegeAndType(vals []string) ([]string, bool) {
	if len(vals) != 2 {
		return nil, false
	}
	var college, typ string
	for _, v := range vals {
		matched := false
		for name := range StrixhavenColleges {
			if strings.EqualFold(v, name) && college == "" {
				college, matched = name, true
			}
		}
		if matched {
			continue
		}
		for _, t := range LorwynCreatureTypes {
			if strings.EqualFold(v, t) && typ == "" {
				typ, matched = t, true
			}
		}
		if !matched {
			return nil, false
		}
	}
	if college == "" || typ == "" {
		return nil, false
	}
	return []string{college, typ}, true
}

// deckChoiceKey is the key List.Choices files a card's choice under.
func deckChoiceKey(c cards.Card) string {
	if c.OracleID != uuid.Nil {
		return c.OracleID.String()
	}
	return strings.ToLower(c.Name)
}

// applyDeckChoice records a row's written choice on the list: normalised
// when the card asks for one and the values fit, and as a refusal for
// Validate otherwise. A choice the card's own deck-checker facts depend on
// is applied to the card here (the Rover's colour identity), so every
// later check reads the card as chosen.
func (l *List) applyDeckChoice(c *cards.Card, written []string, hasMarker bool) {
	rule := deckChoiceRuleOf(*c)
	key := deckChoiceKey(*c)
	switch {
	case rule == nil && !hasMarker:
		return
	case rule == nil:
		l.badChoices = append(l.badChoices, Violation{
			Code:    CodeDeckChoice,
			Card:    c.Name,
			Message: fmt.Sprintf("%q asks for no deck-building choice; remove its {choice: ...}", c.Name),
		})
		return
	}
	vals, ok := rule.normalize(written)
	if !ok {
		// A missing choice is judged once, by Validate, over the whole
		// list (missingDeckChoices), so a card listed twice says it once.
		if hasMarker {
			l.badChoices = append(l.badChoices, Violation{
				Code:    CodeDeckChoice,
				Card:    c.Name,
				Message: fmt.Sprintf("%q: the deck-building choice %q does not fit; write %s after it", c.Name, strings.Join(written, ", "), rule.want),
			})
		}
		return
	}
	if prev, seen := l.Choices[key]; seen && strings.Join(prev, ",") != strings.Join(vals, ",") {
		l.badChoices = append(l.badChoices, Violation{
			Code:    CodeDeckChoice,
			Card:    c.Name,
			Message: fmt.Sprintf("%q is listed with two different deck-building choices; a deck makes one", c.Name),
		})
		return
	}
	if l.Choices == nil {
		l.Choices = map[string][]string{}
	}
	l.Choices[key] = vals
	// The Strixhaven-Lorwyn Rover "has the color identity of the college
	// chosen this way": every later check reads the card as chosen.
	if rule.collegeIdentity {
		c.ColorIdentity = append([]string(nil), StrixhavenColleges[vals[0]]...)
	}
}

// DeckChoiceOf is the normalised deck-building choice the list records for
// c, or nil.
func (l *List) DeckChoiceOf(c cards.Card) []string {
	if l == nil {
		return nil
	}
	return l.Choices[deckChoiceKey(c)]
}

// deckChoiceViolations is every refused choice, and one violation for each
// card that asks for a choice the list does not make.
func deckChoiceViolations(list *List) []Violation {
	vs := append([]Violation(nil), list.badChoices...)
	said := map[string]bool{}
	for _, v := range vs {
		said[v.Card] = true
	}
	commanders := map[string]bool{}
	for _, c := range list.Commanders {
		commanders[deckChoiceKey(c)] = true
	}
	for _, c := range allChoiceCards(list) {
		rule := deckChoiceRuleOf(c)
		if rule == nil || said[c.Name] {
			continue
		}
		if rule.commanderOnly && !commanders[deckChoiceKey(c)] {
			if list.DeckChoiceOf(c) != nil {
				said[c.Name] = true
				vs = append(vs, Violation{
					Code:    CodeDeckChoice,
					Card:    c.Name,
					Message: fmt.Sprintf("%q makes its deck-building choice only as your commander; remove its {choice: ...}", c.Name),
				})
			}
			continue
		}
		if list.DeckChoiceOf(c) != nil {
			continue
		}
		said[c.Name] = true
		vs = append(vs, Violation{
			Code:    CodeDeckChoice,
			Card:    c.Name,
			Message: fmt.Sprintf("%q needs its deck-building choice; write %s after it", c.Name, rule.want),
		})
	}
	return vs
}

// allChoiceCards is every card the deck brings to the game.
func allChoiceCards(list *List) []cards.Card {
	out := append([]cards.Card(nil), list.Commanders...)
	out = append(out, list.Mainboard...)
	if list.Companion != nil {
		out = append(out, *list.Companion)
	}
	out = append(out, list.Sideboard...)
	return out
}
