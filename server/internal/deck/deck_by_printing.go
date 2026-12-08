package deck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// deck_by_printing.go — S82 seam S9-07 (#6479, owner answer Q7 (a)): deck
// rules a commander or companion prints that judge each card by the
// printing the deck names (ADR 0192 §2: a row names its printing), not by
// the card's rules identity.
//
//   - The Mystery Booster: "Rulebreaker companion — A deck with this
//     commander or companion can have ONLY cards from any Mystery Booster
//     set and playtest cards of any color identity, as well as any basic
//     land cards." A card is from a Mystery Booster set when the printing
//     the deck names is in one (Scryfall's set name begins "Mystery
//     Booster": the 2019 set, its playtest cards, Mystery Booster 2, the
//     Commander Edition); it is a playtest card when Scryfall's promo
//     types say "playtest". Those cards, and basic land cards, are of any
//     colour identity.
//   - The Generational Historian: "Before the game begins, if The
//     Generational Historian is your commander, choose a year. Your deck can
//     contain only cards released in that year. (... Specific versions
//     matter.)" The year is the row's deck choice (deck_choices.go); a card
//     was released in it when its printing's release date (Scryfall's
//     released_at) falls in it. The commander is one of the deck's cards
//     (CR 903.5a, "exactly 100 cards, including its commander").

// mysteryBoosterClause is The Mystery Booster's deck rule.
const mysteryBoosterClause = "can have ONLY cards from any Mystery Booster set and playtest cards of any color identity, as well as any basic land cards"

// MysteryBoosterSetPrefix is how Scryfall names every Mystery Booster set.
const MysteryBoosterSetPrefix = "Mystery Booster"

// IsMysteryBoosterPrinting reports whether a printing is in a Mystery
// Booster set.
func IsMysteryBoosterPrinting(c cards.Card) bool {
	return strings.HasPrefix(c.SetName, MysteryBoosterSetPrefix)
}

// IsPlaytestPrinting reports whether a printing is a playtest card.
func IsPlaytestPrinting(c cards.Card) bool { return slices.Contains(c.PromoTypes, "playtest") }

// mysteryBoosterAllows is the Mystery Booster's test for one card.
func mysteryBoosterAllows(c cards.Card) bool {
	return IsMysteryBoosterPrinting(c) || IsPlaytestPrinting(c) || isBasicLand(c)
}

// printsMysteryBoosterRule reports whether c prints the Mystery Booster's
// deck rule.
func printsMysteryBoosterRule(c cards.Card) bool {
	for _, t := range oracleTexts(c) {
		if strings.Contains(t, mysteryBoosterClause) {
			return true
		}
	}
	return false
}

// mysteryBoosterDeck reports whether the deck's commander or companion
// prints the Mystery Booster's rule.
func mysteryBoosterDeck(list *List) bool {
	for _, c := range list.Commanders {
		if printsMysteryBoosterRule(c) {
			return true
		}
	}
	return list.Companion != nil && printsMysteryBoosterRule(*list.Companion)
}

// mysteryBoosterIdentityExempt is "of any color identity" for a card the
// Mystery Booster's rule admits.
func mysteryBoosterIdentityExempt(list *List, c cards.Card) bool {
	return mysteryBoosterDeck(list) && mysteryBoosterAllows(c)
}

// historianYear is the year a commander that prints the Historian's rule
// chose, or "".
func historianYear(list *List) (string, string) {
	for _, cmd := range list.Commanders {
		rule := deckChoiceRuleOf(cmd)
		if rule == nil || rule.phrase != historianPhrase {
			continue
		}
		if ch := list.DeckChoiceOf(cmd); len(ch) == 1 {
			return ch[0], cmd.Name
		}
	}
	return "", ""
}

// historianPhrase is the Historian's deck-choice phrase (deck_choices.go).
const historianPhrase = "choose a year. Your deck can contain only cards released in that year"

// releasedIn reports whether a printing was released in year.
func releasedIn(c cards.Card, year string) bool {
	return len(c.ReleasedAt) >= 4 && c.ReleasedAt[:4] == year
}

// choiceRestrictionViolations are the by-printing deck rules above, for a
// Commander deck. A card is named once however many copies the deck holds.
func choiceRestrictionViolations(list *List) []Violation {
	var vs []Violation
	deck := append(append([]cards.Card(nil), list.Commanders...), list.Mainboard...)
	if mysteryBoosterDeck(list) {
		seen := map[string]bool{}
		for _, c := range deck {
			if seen[c.Name] || mysteryBoosterAllows(c) || printsMysteryBoosterRule(c) {
				continue
			}
			seen[c.Name] = true
			vs = append(vs, Violation{
				Code:    CodeNotLegalInFormat,
				Card:    c.Name,
				Message: fmt.Sprintf("%q is not from a Mystery Booster set, a playtest card or a basic land; The Mystery Booster's deck can have only those (the printing the deck names counts)", c.Name),
			})
		}
	}
	if year, who := historianYear(list); year != "" {
		seen := map[string]bool{}
		for _, c := range deck {
			if seen[c.Name] || releasedIn(c, year) {
				continue
			}
			seen[c.Name] = true
			vs = append(vs, Violation{
				Code:    CodeNotLegalInFormat,
				Card:    c.Name,
				Message: fmt.Sprintf("%q (this printing released %s) was not released in %s, the year %s chose; the printing the deck names counts", c.Name, c.ReleasedAt, year, who),
			})
		}
	}
	return vs
}

// theMysteryBoosterOracleID is The Mystery Booster's oracle ID, for its
// companion condition (the same deck rule, read for a companion).
const theMysteryBoosterOracleID = "a5cd0907-4889-4fe3-b86d-c0d2df4d7674"

func init() {
	companionConditions[theMysteryBoosterOracleID] = companionCondition{
		Text: "your deck can have only cards from a Mystery Booster set, playtest cards and basic land cards (the printing the deck names counts)",
		Offenders: offendersEach(func(c cards.Card) bool {
			return !mysteryBoosterAllows(c) && !printsMysteryBoosterRule(c)
		}),
	}
}
