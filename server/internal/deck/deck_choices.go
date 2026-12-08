package deck

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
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
	// optional is "you may choose": a card with no choice is legal.
	optional bool
	// becomes is The Wondrous Architect's "you may choose a basic land card
	// to become that card": each value is "<basic land>=<card>", and every
	// such basic land card in the deck is seated as that card.
	becomes bool
	// copyOf is Awoken Nephilim's "name a <card> ... is a copy of that
	// card in all zones except it's also Legendary": the one value names
	// the card, which the deck checker and the game read in its place.
	copyOf bool
	// collegeIdentity is the Rover's "This card has the color identity
	// of the college chosen this way": the first value is a college.
	collegeIdentity bool
	// identity, when set, is the card's colour identity as chosen (S10-01:
	// The Faction Dragon's mana cost, Your Favorite Missing Character's
	// colours), applied to the card for every later deck check.
	identity func(vals []string) []string
	// seat, when set, writes the choice onto the seated card's printed
	// values (S10-01, deck_choices_seat.go): a name, colours, a type line,
	// a mana cost, power and toughness, keywords and granted ability
	// bundles that are the card's in every zone and copiable (CR 707.2).
	seat func(vals []string, c *game.Card)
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

// architectTargets are the cards The Wondrous Architect lets a basic land
// card become.
var architectTargets = []string{"Urza's Mine", "Urza's Power Plant", "Urza's Tower"}

// GuildpactNephilim are the Nephilim cards originally printed in Guildpact,
// the cards Awoken Nephilim may name.
var GuildpactNephilim = []string{"Dune-Brood Nephilim", "Glint-Eye Nephilim", "Ink-Treader Nephilim", "Witch-Maw Nephilim", "Yore-Tiller Nephilim"}

var deckChoiceRules = []deckChoiceRule{
	{
		// Awoken Nephilim.
		phrase:    "During deck construction, name a Nephilim card originally printed in Guildpact",
		want:      "a Nephilim card first printed in Guildpact, e.g. {choice: Glint-Eye Nephilim}",
		normalize: choiceGuildpactNephilim,
		copyOf:    true,
	},
	{
		// The Wondrous Architect.
		phrase:        "you may choose a basic land card to become that card before the game begins",
		want:          "pairs of a basic land and an Urza land, e.g. {choice: Mountain=Urza's Mine, Forest=Urza's Tower}",
		normalize:     choiceBasicBecomes,
		commanderOnly: true,
		optional:      true,
		becomes:       true,
	},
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

// choiceGuildpactNephilim reads one Guildpact Nephilim's name.
func choiceGuildpactNephilim(vals []string) ([]string, bool) {
	if len(vals) != 1 {
		return nil, false
	}
	for _, n := range GuildpactNephilim {
		if strings.EqualFold(n, vals[0]) {
			return []string{n}, true
		}
	}
	return nil, false
}

// choiceBasicBecomes reads "<basic>=<Urza land>" pairs: each Urza land at
// most once, each basic land name at most once. Whether the name is a basic
// land card is Resolve's to check against the index.
func choiceBasicBecomes(vals []string) ([]string, bool) {
	if len(vals) == 0 || len(vals) > len(architectTargets) {
		return nil, false
	}
	seenBasic, seenTarget := map[string]bool{}, map[string]bool{}
	var out []string
	for _, v := range vals {
		basic, target, ok := strings.Cut(v, "=")
		basic, target = strings.TrimSpace(basic), strings.TrimSpace(target)
		if !ok || basic == "" {
			return nil, false
		}
		canon := ""
		for _, t := range architectTargets {
			if strings.EqualFold(t, target) {
				canon = t
			}
		}
		if canon == "" || seenTarget[canon] || seenBasic[strings.ToLower(basic)] {
			return nil, false
		}
		seenTarget[canon], seenBasic[strings.ToLower(basic)] = true, true
		out = append(out, basic+"="+canon)
	}
	return out, true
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
func (l *List) applyDeckChoice(idx *cards.Index, c *cards.Card, written []string, hasMarker, isCommander bool) {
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
	if rule.becomes && !l.resolveBecomes(idx, c, vals, isCommander) {
		return
	}
	if rule.copyOf {
		named, ok := idx.FindByName(vals[0])
		if !ok {
			l.badChoices = append(l.badChoices, Violation{
				Code:    CodeDeckChoice,
				Card:    c.Name,
				Message: fmt.Sprintf("%q: %q is not in the card index", c.Name, vals[0]),
			})
			return
		}
		if l.copiesAs == nil {
			l.copiesAs = map[string]cards.Card{}
		}
		l.copiesAs[key] = named
		// "Awoken Nephilim has that card's color identity."
		c.ColorIdentity = append([]string(nil), named.ColorIdentity...)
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
	// S10-01: a choice that sets the card's colours sets its identity.
	if rule.identity != nil {
		c.ColorIdentity = rule.identity(vals)
	}
}

// resolveBecomes looks up each pair of The Wondrous Architect's choice: the
// basic land card and the card it becomes. A commander's pairs are kept for
// ToGameCards (List.becomes); a name that is not a basic land card is
// refused.
func (l *List) resolveBecomes(idx *cards.Index, c *cards.Card, vals []string, isCommander bool) bool {
	targets := map[string]cards.Card{}
	for _, v := range vals {
		basicName, targetName, _ := strings.Cut(v, "=")
		basic, okB := idx.FindByName(basicName)
		target, okT := idx.FindByName(targetName)
		if !okB || !isBasicLand(basic) || !okT {
			l.badChoices = append(l.badChoices, Violation{
				Code:    CodeDeckChoice,
				Card:    c.Name,
				Message: fmt.Sprintf("%q: %q is not a basic land card that can become %s", c.Name, basicName, targetName),
			})
			return false
		}
		targets[strings.ToLower(basic.Name)] = target
	}
	if isCommander {
		if l.becomes == nil {
			l.becomes = map[string]cards.Card{}
		}
		for k, v := range targets {
			l.becomes[k] = v
		}
	}
	return true
}

// becomesViolations is "For each one that isn't in your deck": a basic
// land may not become a card the deck already holds.
func becomesViolations(list *List) []Violation {
	var vs []Violation
	for _, cmd := range list.Commanders {
		rule := deckChoiceRuleOf(cmd)
		if rule == nil || !rule.becomes {
			continue
		}
		for _, v := range list.DeckChoiceOf(cmd) {
			_, target, _ := strings.Cut(v, "=")
			for _, c := range list.Mainboard {
				if strings.EqualFold(c.Name, target) {
					vs = append(vs, Violation{
						Code:    CodeDeckChoice,
						Card:    cmd.Name,
						Message: fmt.Sprintf("%q: the deck already has %s, so no basic land can become it", cmd.Name, target),
					})
					break
				}
			}
		}
	}
	return vs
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
	vs = append(vs, becomesViolations(list)...)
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
		if list.DeckChoiceOf(c) != nil || rule.optional {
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
